package pipeline

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/o-richard/ahadi/internal/worldpop"
)

type featureCollection struct {
	Type     string       `json:"type"`
	Features []geoFeature `json:"features"`
}

type geoFeature struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Geometry   map[string]any `json:"geometry"`
	ID         any            `json:"id,omitempty"`
	BBox       any            `json:"bbox,omitempty"`
}

func PrepareGADM(ctx context.Context, downloader *Downloader, dataDir, country string) ([]Zone, error) {
	country = strings.ToUpper(country)
	rawZip := filepath.Join(dataDir, "raw", "gadm", fmt.Sprintf("gadm41_%s_2.json.zip", country))
	if _, err := downloader.Download(ctx, worldpop.GADMDownloadURL(country), rawZip); err != nil {
		return nil, err
	}

	cacheDir := filepath.Join(dataDir, "cache", "gadm", country)
	sourceJSON := filepath.Join(cacheDir, fmt.Sprintf("gadm41_%s_2.json", country))
	if err := unzipFirstJSON(rawZip, sourceJSON); err != nil {
		return nil, err
	}

	zonedJSON := filepath.Join(cacheDir, fmt.Sprintf("%s_adm2_zones.geojson", strings.ToLower(country)))
	zones, err := addZoneIDs(sourceJSON, zonedJSON, country)
	if err != nil {
		return nil, err
	}

	mapPath := filepath.Join(dataDir, "processed", "maps", strings.ToLower(country)+".geojson")
	if err := writeWebMap(ctx, zonedJSON, mapPath); err != nil {
		return nil, err
	}
	return zones, nil
}

func unzipFirstJSON(zipPath, dest string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()

	for _, file := range reader.File {
		if file.FileInfo().IsDir() || !strings.HasSuffix(strings.ToLower(file.Name), ".json") {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		defer func() { _ = src.Close() }()
		tmp := dest + ".tmp"
		dst, err := os.Create(tmp)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(dst, src)
		closeErr := dst.Close()
		if copyErr != nil {
			_ = os.Remove(tmp)
			return copyErr
		}
		if closeErr != nil {
			_ = os.Remove(tmp)
			return closeErr
		}
		return os.Rename(tmp, dest)
	}
	return fmt.Errorf("no GeoJSON file found in %s", zipPath)
}

func addZoneIDs(source, dest, country string) ([]Zone, error) {
	file, err := os.Open(source)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	var collection featureCollection
	if err := json.NewDecoder(file).Decode(&collection); err != nil {
		return nil, err
	}
	if collection.Type == "" {
		collection.Type = "FeatureCollection"
	}
	zones := make([]Zone, 0, len(collection.Features))
	for i := range collection.Features {
		zoneID := i + 1
		if collection.Features[i].Properties == nil {
			collection.Features[i].Properties = map[string]any{}
		}
		props := collection.Features[i].Properties
		name := propertyString(props, "NAME_2")
		if name == "" {
			name = propertyString(props, "NAME_1")
		}
		parent := propertyString(props, "NAME_1")
		gid := propertyString(props, "GID_2")
		if gid == "" {
			gid = country + "." + strconv.Itoa(zoneID)
		}
		props["zone_id"] = zoneID
		props["zone_key"] = strconv.Itoa(zoneID)
		props["country"] = country
		props["district_name"] = name
		props["parent_name"] = parent
		props["gid"] = gid
		zones = append(zones, Zone{
			ID:      zoneID,
			Country: country,
			GID:     gid,
			Name:    name,
			Parent:  parent,
		})
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return nil, err
	}
	tmp := dest + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return nil, err
	}
	encoder := json.NewEncoder(out)
	if err := encoder.Encode(collection); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return nil, err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return nil, err
	}
	return zones, os.Rename(tmp, dest)
}

func writeWebMap(ctx context.Context, source, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if _, err := exec.LookPath("ogr2ogr"); err != nil {
		return copyFile(source, dest)
	}
	tmp := dest + ".tmp"
	_ = os.Remove(tmp)
	cmd := exec.CommandContext(
		ctx,
		"ogr2ogr",
		"-f", "GeoJSON",
		"-simplify", "0.01",
		"-lco", "COORDINATE_PRECISION=5",
		tmp,
		source,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.Remove(tmp)
		if copyErr := copyFile(source, dest); copyErr != nil {
			return fmt.Errorf("ogr2ogr: %w: %s; fallback copy: %w", err, strings.TrimSpace(string(output)), copyErr)
		}
		return nil
	}
	return os.Rename(tmp, dest)
}

func propertyString(props map[string]any, key string) string {
	value, ok := props[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(typed)
	}
}

func copyFile(source, dest string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".tmp"
	dst, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	if err := os.Rename(tmp, dest); err != nil {
		if errors.Is(err, os.ErrExist) {
			_ = os.Remove(dest)
			return os.Rename(tmp, dest)
		}
		return err
	}
	return nil
}
