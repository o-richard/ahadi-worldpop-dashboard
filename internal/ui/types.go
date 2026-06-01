package ui

import (
	"fmt"
	"math"
	"time"

	"github.com/o-richard/ahadi/internal/data"
	"github.com/o-richard/ahadi/internal/domain"
	"github.com/o-richard/ahadi/internal/pipeline"
)

type PageProps struct {
	Title     string
	Dashboard DashboardProps
}

type DashboardProps struct {
	DataReady     bool
	GeneratedAt   time.Time
	Filters       data.Filters
	Countries     []pipeline.CodeLabel
	Sexes         []pipeline.CodeLabel
	Ages          []pipeline.AgeOption
	Summary       data.SummaryResponse
	Districts     []data.DistrictTotal
	DistrictTotal float64
	DataError     string
}

func DefaultDashboardProps() DashboardProps {
	return DashboardProps{
		Filters: data.Filters{Country: "KEN", Sex: "t", Age: data.AllAges},
		Countries: []pipeline.CodeLabel{
			{Code: "KEN", Label: "Kenya"},
			{Code: "UGA", Label: "Uganda"},
		},
		Sexes: []pipeline.CodeLabel{
			{Code: "t", Label: "Total"},
			{Code: "f", Label: "Female"},
			{Code: "m", Label: "Male"},
		},
		Ages: ageOptionsWithAll(nil),
	}
}

func BuildDashboardProps(store *data.Store, filters data.Filters, dataErr error) DashboardProps {
	props := DefaultDashboardProps()
	props.Filters = filters
	if store == nil {
		props.DataReady = false
		if dataErr != nil {
			props.DataError = dataErr.Error()
		}
		return props
	}

	options := store.Options()
	summary := store.Summary(filters)
	districts := store.Districts(filters)
	props.DataReady = true
	props.GeneratedAt = store.Dataset.GeneratedAt
	props.Countries = options.Countries
	props.Sexes = options.Sexes
	props.Ages = ageOptionsWithAll(options.Ages)
	props.Summary = summary
	props.Districts = districts.Districts
	props.DistrictTotal = districts.Total
	return props
}

func ageOptionsWithAll(ages []pipeline.AgeOption) []pipeline.AgeOption {
	out := []pipeline.AgeOption{{Code: data.AllAges, Label: "All ages", Start: 0, End: -1}}
	if len(ages) > 0 {
		return append(out, ages...)
	}
	for _, age := range domain.AgeGroups {
		out = append(out, pipeline.AgeOption{Code: age.Code, Label: age.Label, Start: age.Start, End: age.End})
	}
	return out
}

func FormatPopulation(value float64) string {
	abs := math.Abs(value)
	switch {
	case abs >= 1_000_000:
		return fmt.Sprintf("%.1fm", value/1_000_000)
	case abs >= 1_000:
		return fmt.Sprintf("%.1fk", value/1_000)
	default:
		return fmt.Sprintf("%.0f", value)
	}
}

func FormatPercent(value float64) string {
	return fmt.Sprintf("%.1f%%", value*100)
}

func CountryLabel(countries []pipeline.CodeLabel, code string) string {
	for _, country := range countries {
		if country.Code == code {
			return country.Label
		}
	}
	return code
}

func AgeLabel(ages []pipeline.AgeOption, code string) string {
	for _, age := range ages {
		if age.Code == code {
			return age.Label
		}
	}
	return code
}

func SexLabel(sexes []pipeline.CodeLabel, code string) string {
	for _, sex := range sexes {
		if sex.Code == code {
			return sex.Label
		}
	}
	return code
}
