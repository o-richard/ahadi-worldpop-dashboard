package pipeline

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type RasterGrid struct {
	Width  int
	Height int
	XMin   float64
	YMin   float64
	XMax   float64
	YMax   float64
}

type gdalInfo struct {
	Size         []int     `json:"size"`
	GeoTransform []float64 `json:"geoTransform"`
}

func ReadRasterGrid(ctx context.Context, rasterPath string) (RasterGrid, error) {
	output, err := exec.CommandContext(ctx, "gdalinfo", "-json", rasterPath).Output()
	if err != nil {
		return RasterGrid{}, err
	}
	var info gdalInfo
	if err := json.Unmarshal(output, &info); err != nil {
		return RasterGrid{}, err
	}
	if len(info.Size) < 2 || len(info.GeoTransform) < 6 {
		return RasterGrid{}, fmt.Errorf("gdalinfo missing size or geotransform for %s", rasterPath)
	}
	width, height := info.Size[0], info.Size[1]
	x0, xres := info.GeoTransform[0], info.GeoTransform[1]
	y0, yres := info.GeoTransform[3], info.GeoTransform[5]
	x1 := x0 + float64(width)*xres
	y1 := y0 + float64(height)*yres
	return RasterGrid{
		Width:  width,
		Height: height,
		XMin:   math.Min(x0, x1),
		YMin:   math.Min(y0, y1),
		XMax:   math.Max(x0, x1),
		YMax:   math.Max(y0, y1),
	}, nil
}

func RasterizeZones(ctx context.Context, zonesGeoJSON, referenceRaster, outputRaster string) error {
	grid, err := ReadRasterGrid(ctx, referenceRaster)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outputRaster), 0o755); err != nil {
		return err
	}
	layer := strings.TrimSuffix(filepath.Base(zonesGeoJSON), filepath.Ext(zonesGeoJSON))
	args := []string{
		"-q",
		"-a", "zone_id",
		"-at",
		"-a_nodata", "0",
		"-init", "0",
		"-ot", "Int32",
		"-of", "GTiff",
		"-te",
		formatFloat(grid.XMin),
		formatFloat(grid.YMin),
		formatFloat(grid.XMax),
		formatFloat(grid.YMax),
		"-ts",
		strconv.Itoa(grid.Width),
		strconv.Itoa(grid.Height),
		"-l", layer,
		zonesGeoJSON,
		outputRaster,
	}
	cmd := exec.CommandContext(ctx, "gdal_rasterize", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gdal_rasterize: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func ReadZoneValues(ctx context.Context, zoneRaster string) ([]int, error) {
	values := make([]int, 0)
	err := streamXYZ(ctx, zoneRaster, func(_ int, raw string) error {
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil
		}
		values = append(values, int(math.Round(value)))
		return nil
	})
	return values, err
}

func AggregateRasterByZone(ctx context.Context, populationRaster string, zoneValues []int) (float64, map[int]float64, error) {
	zoneTotals := map[int]float64{}
	var total float64
	err := streamXYZ(ctx, populationRaster, func(index int, raw string) error {
		if index >= len(zoneValues) {
			return fmt.Errorf("population raster has more cells than zone raster")
		}
		zoneID := zoneValues[index]
		if zoneID <= 0 {
			return nil
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return nil
		}
		total += value
		zoneTotals[zoneID] += value
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	return total, zoneTotals, nil
}

func streamXYZ(ctx context.Context, rasterPath string, visit func(index int, rawValue string) error) error {
	cmd := exec.CommandContext(ctx, "gdal_translate", "-q", "-of", "XYZ", rasterPath, "/vsistdout/")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	index := 0
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}
		if err := visit(index, fields[2]); err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return err
		}
		index++
	}
	if err := scanner.Err(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	return nil
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
