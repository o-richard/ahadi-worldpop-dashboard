package worldpop

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/o-richard/ahadi/internal/domain"
)

const (
	BaseURL = "https://data.worldpop.org/GIS/AgeSex_structures/Global_2015_2030"
	GADMURL = "https://geodata.ucdavis.edu/gadm/gadm4.1/json/gadm41_%s_2.json.zip"
)

var rasterNamePattern = regexp.MustCompile(`^([a-z]{3})_([fmt])_(\d{2})_(\d{4})_CN_1km_R2025A_UA_v1\.tif$`)

type RasterSpec struct {
	Country  string
	Sex      string
	Age      string
	Year     int
	Filename string
	URL      string
}

type RasterMeta struct {
	Country    string `json:"country"`
	Sex        string `json:"sex"`
	Age        string `json:"age"`
	Year       int    `json:"year"`
	Type       string `json:"type"`
	Resolution string `json:"resolution"`
	Release    string `json:"release"`
	Version    string `json:"version"`
}

func RasterFilename(country, sex, age string, year int) string {
	return fmt.Sprintf(
		"%s_%s_%s_%d_CN_1km_R2025A_UA_v1.tif",
		strings.ToLower(country),
		strings.ToLower(sex),
		age,
		year,
	)
}

func RasterURL(country, sex, age string, year int) string {
	return fmt.Sprintf(
		"%s/%s/%d/%s/v1/%s/%s",
		BaseURL,
		domain.Release,
		year,
		strings.ToUpper(country),
		domain.PathPart,
		RasterFilename(country, sex, age, year),
	)
}

func GADMDownloadURL(country string) string {
	return fmt.Sprintf(GADMURL, strings.ToUpper(country))
}

func AllRasterSpecs(countries []string, year int) []RasterSpec {
	var specs []RasterSpec
	for _, country := range countries {
		country = strings.ToUpper(country)
		for _, sex := range domain.Sexes {
			for _, age := range domain.AgeGroups {
				filename := RasterFilename(country, sex.Code, age.Code, year)
				specs = append(specs, RasterSpec{
					Country:  country,
					Sex:      sex.Code,
					Age:      age.Code,
					Year:     year,
					Filename: filename,
					URL:      RasterURL(country, sex.Code, age.Code, year),
				})
			}
		}
	}
	return specs
}

func ParseRasterFilename(name string) (RasterMeta, error) {
	base := filepath.Base(name)
	matches := rasterNamePattern.FindStringSubmatch(base)
	if matches == nil {
		return RasterMeta{}, fmt.Errorf("invalid WorldPop raster filename %q", name)
	}
	year, err := strconv.Atoi(matches[4])
	if err != nil {
		return RasterMeta{}, fmt.Errorf("parse year from %q: %w", name, err)
	}
	country := strings.ToUpper(matches[1])
	sex := strings.ToLower(matches[2])
	age := matches[3]
	if !domain.ValidCountry(country) {
		return RasterMeta{}, fmt.Errorf("unsupported country %q", country)
	}
	if !domain.ValidSex(sex) {
		return RasterMeta{}, fmt.Errorf("unsupported sex %q", sex)
	}
	if !domain.ValidAge(age) {
		return RasterMeta{}, fmt.Errorf("unsupported age code %q", age)
	}
	return RasterMeta{
		Country:    country,
		Sex:        sex,
		Age:        age,
		Year:       year,
		Type:       domain.Type,
		Resolution: domain.Resolution,
		Release:    domain.Release,
		Version:    domain.Version,
	}, nil
}
