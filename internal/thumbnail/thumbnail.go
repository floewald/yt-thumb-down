// Package thumbnail builds YouTube thumbnail URLs and downloads the images.
package thumbnail

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// BaseURL is the base of the YouTube thumbnail image host. It is a package var
// so tests can point it at an httptest server.
var BaseURL = "https://img.youtube.com"

// Resolution identifies a YouTube thumbnail size.
type Resolution int

const (
	// MaxRes is the highest available resolution (maxresdefault).
	MaxRes Resolution = iota + 1
	// HQ is the high-quality thumbnail (hqdefault).
	HQ
	// SD is the standard-definition thumbnail (sddefault).
	SD
	// MQ is the medium-quality thumbnail (mqdefault).
	MQ
)

// name returns the filename stem used by YouTube for the resolution.
func (r Resolution) name() string {
	switch r {
	case MaxRes:
		return "maxresdefault"
	case HQ:
		return "hqdefault"
	case SD:
		return "sddefault"
	case MQ:
		return "mqdefault"
	default:
		return "unknown"
	}
}

// String implements fmt.Stringer.
func (r Resolution) String() string { return r.name() }

// All returns every resolution in descending quality order.
func All() []Resolution { return []Resolution{MaxRes, HQ, SD, MQ} }

// ParseResolution converts a flag value into a Resolution.
func ParseResolution(s string) (Resolution, error) {
	switch s {
	case "maxres":
		return MaxRes, nil
	case "hq":
		return HQ, nil
	case "sd":
		return SD, nil
	case "mq":
		return MQ, nil
	default:
		return 0, fmt.Errorf("invalid resolution %q (want maxres|hq|sd|mq)", s)
	}
}

// URL returns the thumbnail image URL for the given video ID and resolution.
func URL(videoID string, res Resolution) string {
	return fmt.Sprintf("%s/vi/%s/%s.jpg", BaseURL, videoID, res.name())
}

// Fetch performs a GET for the thumbnail and returns its bytes. It returns an
// error for any non-200 response.
func Fetch(ctx context.Context, client *http.Client, videoID string, res Resolution) ([]byte, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, URL(videoID, res), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: unexpected status %d", res, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// Save writes data to <dir>/<videoID>/<name>.jpg, creating directories as
// needed, and returns the written path.
func Save(dir, videoID string, res Resolution, data []byte) (string, error) {
	destDir := filepath.Join(dir, videoID)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(destDir, res.name()+".jpg")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// Download fetches the requested thumbnail and saves it, returning the path.
// If MaxRes is requested but unavailable (non-200), it falls back to HQ.
func Download(ctx context.Context, client *http.Client, dir, videoID string, res Resolution) (string, error) {
	data, err := Fetch(ctx, client, videoID, res)
	if err != nil && res == MaxRes {
		res = HQ
		data, err = Fetch(ctx, client, videoID, res)
	}
	if err != nil {
		return "", err
	}
	return Save(dir, videoID, res, data)
}
