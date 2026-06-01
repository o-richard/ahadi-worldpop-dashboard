package worldpop

import "testing"

func TestRasterURL(t *testing.T) {
	got := RasterURL("KEN", "f", "00", 2025)
	want := "https://data.worldpop.org/GIS/AgeSex_structures/Global_2015_2030/R2025A/2025/KEN/v1/1km_ua/constrained/ken_f_00_2025_CN_1km_R2025A_UA_v1.tif"
	if got != want {
		t.Fatalf("RasterURL() = %q, want %q", got, want)
	}
}

func TestParseRasterFilename(t *testing.T) {
	meta, err := ParseRasterFilename("ken_f_00_2025_CN_1km_R2025A_UA_v1.tif")
	if err != nil {
		t.Fatal(err)
	}
	if meta.Country != "KEN" || meta.Sex != "f" || meta.Age != "00" || meta.Year != 2025 {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
}

func TestParseRasterFilenameRejectsUnknown(t *testing.T) {
	if _, err := ParseRasterFilename("ken_x_00_2025_CN_1km_R2025A_UA_v1.tif"); err == nil {
		t.Fatal("expected invalid sex error")
	}
}
