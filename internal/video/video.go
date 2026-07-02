// Package video parses YouTube video IDs from URLs or bare IDs.
package video

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// idPattern matches a valid 11-character YouTube video ID.
var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// ParseID extracts the 11-character YouTube video ID from any common URL form
// or a bare ID. It returns an error for empty or unrecognized input, or for an
// ID that does not match the 11-character charset [A-Za-z0-9_-].
func ParseID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("empty input")
	}

	// Bare ID.
	if idPattern.MatchString(input) {
		return input, nil
	}

	// Ensure the URL has a scheme so url.Parse populates Host/Path.
	raw := input
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse url %q: %w", input, err)
	}

	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")

	switch {
	case host == "youtu.be":
		// https://youtu.be/<id>
		if id := firstPathSegment(u.Path); id != "" {
			return validate(id)
		}
	case host == "youtube.com" || strings.HasSuffix(host, ".youtube.com"):
		// /watch?v=<id>
		if v := u.Query().Get("v"); v != "" {
			return validate(v)
		}
		// /shorts/<id> or /embed/<id>
		parts := pathSegments(u.Path)
		if len(parts) >= 2 && (parts[0] == "shorts" || parts[0] == "embed") {
			return validate(parts[1])
		}
	}

	return "", fmt.Errorf("could not extract video ID from %q", input)
}

func validate(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("invalid video ID %q", id)
	}
	return id, nil
}

func pathSegments(p string) []string {
	var out []string
	for _, seg := range strings.Split(p, "/") {
		if seg != "" {
			out = append(out, seg)
		}
	}
	return out
}

func firstPathSegment(p string) string {
	segs := pathSegments(p)
	if len(segs) == 0 {
		return ""
	}
	return segs[0]
}
