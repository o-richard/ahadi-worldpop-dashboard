package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/o-richard/ahadi/internal/domain"
	"github.com/o-richard/ahadi/internal/pipeline"
)

const AllAges = "all"

type Store struct {
	Dataset pipeline.ProcessedDataset
}

type Filters struct {
	Country string `json:"country"`
	Sex     string `json:"sex"`
	Age     string `json:"age"`
}

type OptionsResponse struct {
	Countries []pipeline.CodeLabel `json:"countries"`
	Sexes     []pipeline.CodeLabel `json:"sexes"`
	Ages      []pipeline.AgeOption `json:"ages"`
}

type SummaryResponse struct {
	Filters        Filters    `json:"filters"`
	GeneratedAt    time.Time  `json:"generated_at"`
	SelectedTotal  float64    `json:"selected_total"`
	Children       Indicator  `json:"children"`
	WorkingAge     Indicator  `json:"working_age"`
	OlderAdults    Indicator  `json:"older_adults"`
	SexSplit       []SexTotal `json:"sex_split"`
	Interpretation string     `json:"interpretation"`
}

type Indicator struct {
	Label      string  `json:"label"`
	Population float64 `json:"population"`
	Share      float64 `json:"share"`
}

type SexTotal struct {
	Sex        string  `json:"sex"`
	Label      string  `json:"label"`
	Population float64 `json:"population"`
}

type AgeSexResponse struct {
	Filters Filters      `json:"filters"`
	Country string       `json:"country"`
	Ages    []AgeSexBand `json:"ages"`
}

type AgeSexBand struct {
	Age    string  `json:"age"`
	Label  string  `json:"label"`
	Start  int     `json:"start"`
	Female float64 `json:"female"`
	Male   float64 `json:"male"`
	Total  float64 `json:"total"`
}

type DistrictsResponse struct {
	Filters   Filters         `json:"filters"`
	Total     float64         `json:"total"`
	Districts []DistrictTotal `json:"districts"`
}

type DistrictTotal struct {
	ZoneID     int     `json:"zone_id"`
	GID        string  `json:"gid"`
	Name       string  `json:"name"`
	Parent     string  `json:"parent"`
	Population float64 `json:"population"`
}

func Load(dataDir string) (*Store, error) {
	path := filepath.Join(dataDir, "processed", "dashboard.json")
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	var dataset pipeline.ProcessedDataset
	if err := json.NewDecoder(file).Decode(&dataset); err != nil {
		return nil, err
	}
	return &Store{Dataset: dataset}, nil
}

func Missing(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}

func (s *Store) Options() OptionsResponse {
	return OptionsResponse{
		Countries: s.Dataset.Options.Countries,
		Sexes:     s.Dataset.Options.Sexes,
		Ages:      s.Dataset.Options.Ages,
	}
}

func (s *Store) FiltersFromQuery(query url.Values) Filters {
	filters := Filters{
		Country: strings.ToUpper(query.Get("country")),
		Sex:     strings.ToLower(query.Get("sex")),
		Age:     query.Get("age"),
	}
	if !domain.ValidCountry(filters.Country) {
		filters.Country = "KEN"
	}
	if !domain.ValidSex(filters.Sex) {
		filters.Sex = "t"
	}
	if filters.Age == "" {
		filters.Age = AllAges
	}
	if filters.Age != AllAges && !domain.ValidAge(filters.Age) {
		filters.Age = AllAges
	}
	return filters
}

func (s *Store) Summary(filters Filters) SummaryResponse {
	filters = normalizeFilters(filters)
	selected := s.nationalTotal(filters.Country, filters.Sex, filters.Age)
	allSexAgesTotal := s.nationalTotal(filters.Country, filters.Sex, AllAges)
	children := s.indicator(filters.Country, filters.Sex, "Children 0-14", domain.IsChild, allSexAgesTotal)
	workingAge := s.indicator(filters.Country, filters.Sex, "Working age 15-64", domain.IsWorkingAge, allSexAgesTotal)
	olderAdults := s.indicator(filters.Country, filters.Sex, "Older adults 65+", domain.IsOlderAdult, allSexAgesTotal)

	return SummaryResponse{
		Filters:        filters,
		GeneratedAt:    s.Dataset.GeneratedAt,
		SelectedTotal:  selected,
		Children:       children,
		WorkingAge:     workingAge,
		OlderAdults:    olderAdults,
		SexSplit:       s.sexSplit(filters.Country, filters.Sex, filters.Age),
		Interpretation: interpret(filters.Country, children.Share, olderAdults.Share),
	}
}

func (s *Store) AgeSex(filters Filters) AgeSexResponse {
	filters = normalizeFilters(filters)
	response := AgeSexResponse{Filters: filters, Country: filters.Country}
	for _, age := range domain.AgeGroups {
		if filters.Age != AllAges && age.Code != filters.Age {
			continue
		}
		response.Ages = append(response.Ages, AgeSexBand{
			Age:    age.Code,
			Label:  age.Label,
			Start:  age.Start,
			Female: s.nationalTotal(filters.Country, "f", age.Code),
			Male:   s.nationalTotal(filters.Country, "m", age.Code),
			Total:  s.nationalTotal(filters.Country, "t", age.Code),
		})
	}
	return response
}

func (s *Store) Districts(filters Filters) DistrictsResponse {
	filters = normalizeFilters(filters)
	totalsByZone := map[int]DistrictTotal{}
	var total float64
	for _, zone := range s.Dataset.Zones {
		if zone.Country != filters.Country {
			continue
		}
		totalsByZone[zone.ID] = DistrictTotal{
			ZoneID: zone.ID,
			GID:    zone.GID,
			Name:   zone.Name,
			Parent: zone.Parent,
		}
	}
	for _, record := range s.Dataset.Districts {
		if record.Country != filters.Country || record.Sex != filters.Sex {
			continue
		}
		if filters.Age != AllAges && record.Age != filters.Age {
			continue
		}
		item := totalsByZone[record.ZoneID]
		item.Population += record.Population
		totalsByZone[record.ZoneID] = item
		total += record.Population
	}
	districts := make([]DistrictTotal, 0, len(totalsByZone))
	for _, item := range totalsByZone {
		districts = append(districts, item)
	}
	sort.Slice(districts, func(i, j int) bool {
		if nearlyEqual(districts[i].Population, districts[j].Population) {
			return districts[i].Name < districts[j].Name
		}
		return districts[i].Population > districts[j].Population
	})
	return DistrictsResponse{
		Filters:   filters,
		Total:     total,
		Districts: districts,
	}
}

func (s *Store) nationalTotal(country, sex, age string) float64 {
	var total float64
	for _, record := range s.Dataset.National {
		if record.Country != country || record.Sex != sex {
			continue
		}
		if age != AllAges && record.Age != age {
			continue
		}
		total += record.Population
	}
	return total
}

func (s *Store) indicator(country, sex, label string, include func(domain.AgeGroup) bool, denominator float64) Indicator {
	var population float64
	for _, record := range s.Dataset.National {
		if record.Country != country || record.Sex != sex {
			continue
		}
		age, ok := domain.AgeByCode(record.Age)
		if !ok || !include(age) {
			continue
		}
		population += record.Population
	}
	return Indicator{
		Label:      label,
		Population: population,
		Share:      ratio(population, denominator),
	}
}

func (s *Store) sexSplit(country, sex, age string) []SexTotal {
	if sex != "t" {
		return []SexTotal{{
			Sex:        sex,
			Label:      domain.SexLabel(sex),
			Population: s.nationalTotal(country, sex, age),
		}}
	}
	return []SexTotal{
		{Sex: "f", Label: domain.SexLabel("f"), Population: s.nationalTotal(country, "f", age)},
		{Sex: "m", Label: domain.SexLabel("m"), Population: s.nationalTotal(country, "m", age)},
	}
}

func normalizeFilters(filters Filters) Filters {
	filters.Country = strings.ToUpper(filters.Country)
	filters.Sex = strings.ToLower(filters.Sex)
	if !domain.ValidCountry(filters.Country) {
		filters.Country = "KEN"
	}
	if !domain.ValidSex(filters.Sex) {
		filters.Sex = "t"
	}
	if filters.Age == "" {
		filters.Age = AllAges
	}
	if filters.Age != AllAges && !domain.ValidAge(filters.Age) {
		filters.Age = AllAges
	}
	return filters
}

func ratio(numerator, denominator float64) float64 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

func interpret(country string, childShare, olderShare float64) string {
	name := domain.CountryName(country)
	switch {
	case childShare >= 0.40:
		return fmt.Sprintf("%s has a strongly youthful profile, so immunisation, maternal-child health, school health, and outbreak preparedness for child-serving systems should remain high-priority planning areas.", name)
	case olderShare >= 0.08:
		return fmt.Sprintf("%s shows a visible older-adult service burden alongside routine primary care needs, making chronic-care access and continuity important in district planning.", name)
	default:
		return fmt.Sprintf("%s has a broad working-age base with continued demand across primary care, reproductive health, and labour-linked public-health services.", name)
	}
}

func nearlyEqual(left, right float64) bool {
	return math.Abs(left-right) < 0.000001
}
