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
//
// Go tip: making this a var (not a const) is a common testing seam — a test can
// temporarily reassign BaseURL to a fake local server so no real network call
// happens, then restore it.
var BaseURL = "https://img.youtube.com"

// Resolution identifies a YouTube thumbnail size.
//
// Go tip: Go has no `enum` keyword. The idiom is a named integer type plus a set
// of typed constants (below). This gives type safety: a plain int won't be
// accepted where a Resolution is required.
type Resolution int

// Go tip: `iota` is a counter that resets to 0 in each const block and
// increments per line. `iota + 1` here makes the values 1,2,3,4 so the zero
// value (0) stays "unset/invalid" rather than accidentally meaning MaxRes.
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
//
// Go tip: `(r Resolution)` before the name is the RECEIVER — it makes this a
// method on Resolution, called as `res.name()`. It's a value receiver, so `r` is
// a copy (fine for a small int type).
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
//
// Go tip: interfaces in Go are satisfied IMPLICITLY — there's no "implements"
// keyword. Because Resolution has a String() string method, it automatically
// satisfies the fmt.Stringer interface, so fmt.Println(res) prints "hqdefault".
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
	// Sprintf builds a string from a format template; %s inserts a string.
	// res.name() is called implicitly here via %s because Resolution is a Stringer.
	return fmt.Sprintf("%s/vi/%s/%s.jpg", BaseURL, videoID, res.name())
}

// Fetch performs a GET for the thumbnail and returns its bytes. It returns an
// error for any non-200 response.
//
// Go tip: ctx (context.Context) is threaded through network calls so the request
// can be cancelled or time out. The caller decides the deadline; Fetch just
// honors it.
func Fetch(ctx context.Context, client *http.Client, videoID string, res Resolution) ([]byte, error) {
	// client is a pointer (*http.Client); nil means "caller didn't supply one",
	// so we fall back to the shared default client.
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
	// Go tip: `defer` schedules this to run when the function returns, no matter
	// which return path is taken. Closing the response body is required to avoid
	// leaking connections.
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: unexpected status %d", res, resp.StatusCode)
	}
	// io.ReadAll drains the whole body into a byte slice.
	return io.ReadAll(resp.Body)
}

// Save writes data to <dir>/<videoID>/<name>.jpg, creating directories as
// needed, and returns the written path.
func Save(dir, videoID string, res Resolution, data []byte) (string, error) {
	// filepath.Join builds an OS-correct path (/ vs \) from parts.
	destDir := filepath.Join(dir, videoID)
	// 0o755 is an octal Unix permission (rwxr-xr-x). The 0o prefix means octal.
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
//
// Go tip: not every video has a maxresdefault image, so we retry once at HQ.
// Reassigning `res` and `data` here is fine — Go lets you reuse variables.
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
