// Package video parses YouTube video IDs from URLs or bare IDs.
//
// Go tip: a package is a directory of .go files sharing this `package` name.
// Everything here belongs to package "video"; other packages import it by path.
package video

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// idPattern matches a valid 11-character YouTube video ID.
//
// Go tip: this runs once when the package loads (a package-level var). MustCompile
// panics if the pattern is invalid — acceptable here because the pattern is a
// constant we control, so a bad regex is a programming bug, not a runtime input.
var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// ParseID extracts the 11-character YouTube video ID from any common URL form
// or a bare ID. It returns an error for empty or unrecognized input, or for an
// ID that does not match the 11-character charset [A-Za-z0-9_-].
//
// Go tip: functions often return two values — the result AND an error. The
// caller is expected to check the error. This is Go's standard alternative to
// exceptions: `id, err := ParseID(x); if err != nil { ... }`.
func ParseID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		// errors.New makes a simple error with a fixed message.
		return "", errors.New("empty input")
	}

	// Bare ID: if the whole input already looks like an ID, we're done.
	if idPattern.MatchString(input) {
		return input, nil // nil error means success.
	}

	// url.Parse needs a scheme (https://) to fill in Host and Path correctly.
	// Without one it treats the whole string as a path.
	raw := input
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		// fmt.Errorf with %w WRAPS the original error, so callers can still
		// inspect it later with errors.Is / errors.As. %q quotes the string.
		return "", fmt.Errorf("parse url %q: %w", input, err)
	}

	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")

	// Go tip: a `switch` with no value after it is a clean way to write an
	// if/else-if chain — each `case` is just a boolean condition.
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

// validate confirms a candidate string is a well-formed ID.
//
// Go tip: lowercase names (validate, pathSegments) are UNEXPORTED — visible only
// inside this package. Uppercase names (ParseID) are exported to other packages.
func validate(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("invalid video ID %q", id)
	}
	return id, nil
}

// pathSegments splits a URL path into its non-empty segments.
func pathSegments(p string) []string {
	// Go tip: a nil slice is a valid empty slice — append works on it directly,
	// so there's no need to pre-allocate `out`.
	var out []string
	for _, seg := range strings.Split(p, "/") {
		if seg != "" {
			out = append(out, seg)
		}
	}
	return out
}

// firstPathSegment returns the first non-empty path segment, or "".
func firstPathSegment(p string) string {
	segs := pathSegments(p)
	if len(segs) == 0 {
		return ""
	}
	return segs[0]
}
