package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/o-richard/ahadi/internal/domain"
	"github.com/o-richard/ahadi/internal/worldpop"
)

type Options struct {
	DataDir   string
	Year      int
	Countries []string
}

func Run(ctx context.Context, opts Options) error {
	if opts.DataDir == "" {
		opts.DataDir = "data"
	}
	if opts.Year == 0 {
		opts.Year = domain.Year
	}
	if len(opts.Countries) == 0 {
		for _, country := range domain.Countries {
			opts.Countries = append(opts.Countries, country.Code)
		}
	}
	for i := range opts.Countries {
		opts.Countries[i] = strings.ToUpper(strings.TrimSpace(opts.Countries[i]))
		if !domain.ValidCountry(opts.Countries[i]) {
			return fmt.Errorf("unsupported country %q", opts.Countries[i])
		}
	}

	manifestPath := filepath.Join(opts.DataDir, "cache", "manifest.json")
	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		return err
	}
	downloader := NewDownloader(manifest, manifestPath)

	specs := worldpop.AllRasterSpecs(opts.Countries, opts.Year)
	rasterPaths := map[string]string{}
	for _, spec := range specs {
		dest := filepath.Join(opts.DataDir, "raw", "worldpop", fmt.Sprint(spec.Year), spec.Country, spec.Filename)
		if _, err := downloader.Download(ctx, spec.URL, dest); err != nil {
			return err
		}
		rasterPaths[spec.Filename] = dest
	}

	var allZones []Zone
	zonesByCountry := map[string][]Zone{}
	for _, country := range opts.Countries {
		zones, err := PrepareGADM(ctx, downloader, opts.DataDir, country)
		if err != nil {
			return err
		}
		zonesByCountry[country] = zones
		allZones = append(allZones, zones...)
	}

	var national []NationalRecord
	var districts []DistrictRecord
	for _, country := range opts.Countries {
		countrySpecs := worldpop.AllRasterSpecs([]string{country}, opts.Year)
		if len(countrySpecs) == 0 {
			continue
		}
		reference := rasterPaths[countrySpecs[0].Filename]
		zoneSource := filepath.Join(opts.DataDir, "cache", "gadm", country, strings.ToLower(country)+"_adm2_zones.geojson")
		zoneRaster := filepath.Join(opts.DataDir, "cache", "zones", strings.ToLower(country)+"_zones.tif")
		if err := RasterizeZones(ctx, zoneSource, reference, zoneRaster); err != nil {
			return err
		}
		zoneValues, err := ReadZoneValues(ctx, zoneRaster)
		if err != nil {
			return err
		}
		for _, spec := range countrySpecs {
			rasterPath := rasterPaths[spec.Filename]
			total, zoneTotals, err := AggregateRasterByZone(ctx, rasterPath, zoneValues)
			if err != nil {
				return fmt.Errorf("aggregate %s: %w", spec.Filename, err)
			}
			national = append(national, NationalRecord{
				Country:    spec.Country,
				Sex:        spec.Sex,
				Age:        spec.Age,
				Population: total,
			})
			for _, zone := range zonesByCountry[country] {
				districts = append(districts, DistrictRecord{
					Country:    spec.Country,
					ZoneID:     zone.ID,
					GID:        zone.GID,
					Name:       zone.Name,
					Parent:     zone.Parent,
					Sex:        spec.Sex,
					Age:        spec.Age,
					Population: zoneTotals[zone.ID],
				})
			}
		}
	}

	sort.Slice(national, func(i, j int) bool {
		return national[i].Country+national[i].Sex+national[i].Age < national[j].Country+national[j].Sex+national[j].Age
	})
	sort.Slice(districts, func(i, j int) bool {
		left := fmt.Sprintf("%s:%06d:%s:%s", districts[i].Country, districts[i].ZoneID, districts[i].Sex, districts[i].Age)
		right := fmt.Sprintf("%s:%06d:%s:%s", districts[j].Country, districts[j].ZoneID, districts[j].Sex, districts[j].Age)
		return left < right
	})

	dataset := ProcessedDataset{
		GeneratedAt: time.Now().UTC(),
		Source: SourceMetadata{
			Year:       opts.Year,
			Release:    domain.Release,
			Version:    domain.Version,
			Resolution: domain.PathPart,
			Countries:  opts.Countries,
		},
		Options:   buildDatasetOptions(),
		Zones:     allZones,
		National:  national,
		Districts: districts,
	}
	return WriteDataset(filepath.Join(opts.DataDir, "processed", "dashboard.json"), dataset)
}

func WriteDataset(path string, dataset ProcessedDataset) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(dataset); err != nil {
		_ = file.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func buildDatasetOptions() DatasetOptions {
	options := DatasetOptions{}
	for _, country := range domain.Countries {
		options.Countries = append(options.Countries, CodeLabel{Code: country.Code, Label: country.Name})
	}
	for _, sex := range domain.Sexes {
		options.Sexes = append(options.Sexes, CodeLabel{Code: sex.Code, Label: sex.Label})
	}
	for _, age := range domain.AgeGroups {
		options.Ages = append(options.Ages, AgeOption{
			Code:  age.Code,
			Label: age.Label,
			Start: age.Start,
			End:   age.End,
		})
	}
	return options
}
