package pipeline

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloaderSkipsFreshFiles(t *testing.T) {
	var hits int

	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	downloader := NewDownloader(manifest, manifestPath)
	downloader.Client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		hits++
		return response(http.StatusOK, "ok"), nil
	})}
	dest := filepath.Join(dir, "file.txt")

	changed, err := downloader.Download(context.Background(), "https://example.test/file.txt", dest)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("first download should change destination")
	}
	changed, err = downloader.Download(context.Background(), "https://example.test/file.txt", dest)
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("fresh file should be skipped")
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1", hits)
	}
}

func TestDownloaderDoesNotPromoteFailedDownload(t *testing.T) {
	dir := t.TempDir()
	manifest := &Manifest{Entries: map[string]ManifestEntry{}}
	downloader := NewDownloader(manifest, "")
	downloader.Client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return response(http.StatusInternalServerError, "nope"), nil
	})}
	dest := filepath.Join(dir, "file.txt")

	if _, err := downloader.Download(context.Background(), "https://example.test/file.txt", dest); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination should not exist after failed download: %v", err)
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Fatalf("partial file should be removed after failed download: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func response(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewBufferString(body)),
	}
}
