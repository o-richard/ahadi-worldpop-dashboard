package data

import (
	"net/url"
	"testing"
	"time"

	"github.com/o-richard/ahadi/internal/pipeline"
)

func TestSummaryIndicatorsAndFilters(t *testing.T) {
	store := fixtureStore()
	filters := store.FiltersFromQuery(url.Values{"country": {"KEN"}, "sex": {"t"}, "age": {"all"}})
	summary := store.Summary(filters)
	if summary.SelectedTotal != 100 {
		t.Fatalf("selected total = %v, want 100", summary.SelectedTotal)
	}
	if summary.Children.Population != 40 || summary.WorkingAge.Population != 50 || summary.OlderAdults.Population != 10 {
		t.Fatalf("unexpected indicators: %+v %+v %+v", summary.Children, summary.WorkingAge, summary.OlderAdults)
	}
}

func TestDistrictFiltering(t *testing.T) {
	store := fixtureStore()
	response := store.Districts(Filters{Country: "KEN", Sex: "t", Age: "00"})
	if response.Total != 40 {
		t.Fatalf("district total = %v, want 40", response.Total)
	}
	if len(response.Districts) != 2 {
		t.Fatalf("district count = %d, want 2", len(response.Districts))
	}
	if response.Districts[0].Name != "West" || response.Districts[0].Population != 25 {
		t.Fatalf("districts not sorted by population: %+v", response.Districts)
	}
}

func TestAgeSexHonorsAgeFilter(t *testing.T) {
	store := fixtureStore()
	response := store.AgeSex(Filters{Country: "KEN", Sex: "f", Age: "00"})
	if len(response.Ages) != 1 {
		t.Fatalf("age band count = %d, want 1", len(response.Ages))
	}
	if response.Ages[0].Age != "00" || response.Ages[0].Female != 18 || response.Ages[0].Male != 22 {
		t.Fatalf("unexpected age-sex response: %+v", response.Ages[0])
	}
}

func TestSexSplitHonorsSexFilter(t *testing.T) {
	store := fixtureStore()
	summary := store.Summary(Filters{Country: "KEN", Sex: "f", Age: "00"})
	if len(summary.SexSplit) != 1 {
		t.Fatalf("sex split count = %d, want 1", len(summary.SexSplit))
	}
	if summary.SexSplit[0].Sex != "f" || summary.SexSplit[0].Population != 18 {
		t.Fatalf("unexpected sex split: %+v", summary.SexSplit)
	}
}

func fixtureStore() *Store {
	return &Store{Dataset: pipeline.ProcessedDataset{
		GeneratedAt: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
		Options: pipeline.DatasetOptions{
			Countries: []pipeline.CodeLabel{{Code: "KEN", Label: "Kenya"}},
			Sexes:     []pipeline.CodeLabel{{Code: "t", Label: "Total"}},
			Ages:      []pipeline.AgeOption{{Code: "00", Label: "0-11 months"}, {Code: "15", Label: "15-19"}, {Code: "65", Label: "65-69"}},
		},
		Zones: []pipeline.Zone{
			{ID: 1, Country: "KEN", GID: "KEN.1", Name: "East", Parent: "A"},
			{ID: 2, Country: "KEN", GID: "KEN.2", Name: "West", Parent: "A"},
		},
		National: []pipeline.NationalRecord{
			{Country: "KEN", Sex: "t", Age: "00", Population: 40},
			{Country: "KEN", Sex: "t", Age: "15", Population: 50},
			{Country: "KEN", Sex: "t", Age: "65", Population: 10},
			{Country: "KEN", Sex: "f", Age: "00", Population: 18},
			{Country: "KEN", Sex: "m", Age: "00", Population: 22},
		},
		Districts: []pipeline.DistrictRecord{
			{Country: "KEN", ZoneID: 1, GID: "KEN.1", Name: "East", Parent: "A", Sex: "t", Age: "00", Population: 15},
			{Country: "KEN", ZoneID: 2, GID: "KEN.2", Name: "West", Parent: "A", Sex: "t", Age: "00", Population: 25},
		},
	}}
}
