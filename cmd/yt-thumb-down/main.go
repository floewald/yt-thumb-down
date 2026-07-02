// Command yt-thumb-down downloads YouTube video thumbnails.
//
// Go tip: `package main` plus a `func main()` marks an executable program (not a
// library). `go build ./cmd/yt-thumb-down` produces the binary. Reusable logic
// lives in the internal/ packages; this file just wires them to the command line.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	// Local packages are imported by their full module path. The last segment
	// (video, thumbnail) is the name you use in the code below.
	"github.com/floewald/yt-thumb-down/internal/thumbnail"
	"github.com/floewald/yt-thumb-down/internal/video"
)

// main is the entry point. We keep it tiny: call run() and translate any error
// into a process exit code. This makes the real logic (run) easy to test.
func main() {
	// os.Args[0] is the program name, so [1:] is the actual user arguments.
	if err := run(os.Args[1:]); err != nil {
		// Errors go to stderr; os.Exit(1) signals failure to the shell.
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("yt-thumb-down", flag.ContinueOnError)
	// Go tip: flag functions return POINTERS. `out` is a *string; its value is
	// only filled in after fs.Parse runs, so we read it later as *out.
	out := fs.String("out", "./out", "output directory")
	res := fs.String("res", "maxres", "resolution: maxres|hq|sd|mq|all")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: yt-thumb-down [flags] <url-or-id>\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	// After parsing, fs.Args() holds the leftover non-flag arguments. We expect
	// exactly one: the URL or ID.
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one <url-or-id> argument, got %d", fs.NArg())
	}

	id, err := video.ParseID(fs.Arg(0))
	if err != nil {
		return err
	}

	resolutions, err := resolutions(*res)
	if err != nil {
		return err
	}

	// Go tip: context.WithTimeout gives every network call a hard 30s budget.
	// `defer cancel()` releases the timer when run() returns — always pair them.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 30 * time.Second}

	// `range` over a slice yields index, value; `_` discards the index we don't need.
	for _, r := range resolutions {
		path, err := thumbnail.Download(ctx, client, *out, id, r)
		if err != nil {
			// %w wraps the underlying error while adding context about which
			// resolution failed.
			return fmt.Errorf("download %s: %w", r, err)
		}
		fmt.Println("saved:", path)
	}
	return nil
}

// resolutions maps the --res flag value to the resolutions to download.
// "all" expands to every size; anything else is a single named resolution.
func resolutions(flagVal string) ([]thumbnail.Resolution, error) {
	if flagVal == "all" {
		return thumbnail.All(), nil
	}
	r, err := thumbnail.ParseResolution(flagVal)
	if err != nil {
		return nil, err
	}
	return []thumbnail.Resolution{r}, nil
}
