package pipeline

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Manifest struct {
	Entries map[string]ManifestEntry `json:"entries"`
}

type ManifestEntry struct {
	URL          string    `json:"url"`
	Path         string    `json:"path"`
	Size         int64     `json:"size"`
	SHA256       string    `json:"sha256"`
	DownloadedAt time.Time `json:"downloaded_at"`
}

func LoadManifest(path string) (*Manifest, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Manifest{Entries: map[string]ManifestEntry{}}, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	var manifest Manifest
	if err := json.NewDecoder(file).Decode(&manifest); err != nil {
		return nil, err
	}
	if manifest.Entries == nil {
		manifest.Entries = map[string]ManifestEntry{}
	}
	return &manifest, nil
}

func (m *Manifest) Save(path string) error {
	if m.Entries == nil {
		m.Entries = map[string]ManifestEntry{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(m); err != nil {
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

func (m *Manifest) Fresh(url, dest string) bool {
	entry, ok := m.Entries[url]
	if !ok || entry.Path != dest {
		return false
	}
	info, err := os.Stat(dest)
	if err != nil {
		return false
	}
	return info.Size() == entry.Size && entry.Size > 0
}
