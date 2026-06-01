package pipeline

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAggregateRasterByZoneWithFixture(t *testing.T) {
	if _, err := exec.LookPath("gdal_rasterize"); err != nil {
		t.Skip("gdal_rasterize not installed")
	}
	if _, err := exec.LookPath("gdal_translate"); err != nil {
		t.Skip("gdal_translate not installed")
	}
	if _, err := exec.LookPath("gdalinfo"); err != nil {
		t.Skip("gdalinfo not installed")
	}

	ctx := context.Background()
	dir := t.TempDir()
	zones := filepath.Join(dir, "zones.geojson")
	popCells := filepath.Join(dir, "pop_cells.geojson")
	popRaster := filepath.Join(dir, "pop.tif")
	zoneRaster := filepath.Join(dir, "zones.tif")

	writeFile(t, zones, `{
  "type": "FeatureCollection",
  "features": [
    {"type":"Feature","properties":{"zone_id":1},"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,2],[0,2],[0,0]]]}},
    {"type":"Feature","properties":{"zone_id":2},"geometry":{"type":"Polygon","coordinates":[[[1,0],[2,0],[2,2],[1,2],[1,0]]]}}
  ]
}`)
	writeFile(t, popCells, `{
  "type": "FeatureCollection",
  "features": [
    {"type":"Feature","properties":{"pop":1},"geometry":{"type":"Polygon","coordinates":[[[0,1],[1,1],[1,2],[0,2],[0,1]]]}},
    {"type":"Feature","properties":{"pop":2},"geometry":{"type":"Polygon","coordinates":[[[1,1],[2,1],[2,2],[1,2],[1,1]]]}},
    {"type":"Feature","properties":{"pop":3},"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1],[0,0]]]}},
    {"type":"Feature","properties":{"pop":4},"geometry":{"type":"Polygon","coordinates":[[[1,0],[2,0],[2,1],[1,1],[1,0]]]}}
  ]
}`)

	runGDAL(t, "gdal_rasterize", "-q", "-a", "pop", "-a_nodata", "0", "-init", "0", "-ot", "Float32", "-of", "GTiff", "-te", "0", "0", "2", "2", "-ts", "2", "2", "-l", "pop_cells", popCells, popRaster)
	if err := RasterizeZones(ctx, zones, popRaster, zoneRaster); err != nil {
		t.Fatal(err)
	}
	zoneValues, err := ReadZoneValues(ctx, zoneRaster)
	if err != nil {
		t.Fatal(err)
	}
	total, zoneTotals, err := AggregateRasterByZone(ctx, popRaster, zoneValues)
	if err != nil {
		t.Fatal(err)
	}
	if total != 10 {
		t.Fatalf("total = %v, want 10", total)
	}
	if zoneTotals[1] != 4 || zoneTotals[2] != 6 {
		t.Fatalf("zone totals = %+v, want zone 1=4 and zone 2=6", zoneTotals)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runGDAL(t *testing.T, name string, args ...string) {
	t.Helper()
	output, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", name, err, output)
	}
}
