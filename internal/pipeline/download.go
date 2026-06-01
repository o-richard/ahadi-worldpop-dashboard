package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type Downloader struct {
	Client       *http.Client
	Manifest     *Manifest
	ManifestPath string
}

func NewDownloader(manifest *Manifest, manifestPath string) *Downloader {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext
	tr.TLSHandshakeTimeout = 45 * time.Second
	tr.ResponseHeaderTimeout = 60 * time.Second
	tr.IdleConnTimeout = 90 * time.Second
	tr.MaxIdleConns = 100
	tr.MaxIdleConnsPerHost = 4

	return &Downloader{
		Client: &http.Client{
			Transport: tr,
			Timeout:   30 * time.Minute,
		},
		Manifest:     manifest,
		ManifestPath: manifestPath,
	}
}

func (d *Downloader) Download(ctx context.Context, url, dest string) (bool, error) {
	if d.Manifest != nil && d.Manifest.Fresh(url, dest) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	client := d.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return false, fmt.Errorf("download %s: %s", url, resp.Status)
	}

	tmp := dest + ".part"
	_ = os.Remove(tmp)
	file, err := os.Create(tmp)
	if err != nil {
		return false, err
	}

	hasher := sha256.New()
	size, copyErr := copyHash(file, resp.Body, hasher)
	closeErr := file.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return false, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return false, closeErr
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return false, err
	}

	if d.Manifest != nil {
		d.Manifest.Entries[url] = ManifestEntry{
			URL:          url,
			Path:         dest,
			Size:         size,
			SHA256:       hex.EncodeToString(hasher.Sum(nil)),
			DownloadedAt: time.Now().UTC(),
		}
		if d.ManifestPath != "" {
			if err := d.Manifest.Save(d.ManifestPath); err != nil {
				return true, err
			}
		}
	}
	return true, nil
}

func copyHash(dst io.Writer, src io.Reader, hasher hash.Hash) (int64, error) {
	return io.Copy(io.MultiWriter(dst, hasher), src)
}
