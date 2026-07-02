// Command yt-thumb-down downloads YouTube video thumbnails.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/floewald/yt-thumb-down/internal/thumbnail"
	"github.com/floewald/yt-thumb-down/internal/video"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("yt-thumb-down", flag.ContinueOnError)
	out := fs.String("out", "./out", "output directory")
	res := fs.String("res", "maxres", "resolution: maxres|hq|sd|mq|all")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: yt-thumb-down [flags] <url-or-id>\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 30 * time.Second}

	for _, r := range resolutions {
		path, err := thumbnail.Download(ctx, client, *out, id, r)
		if err != nil {
			return fmt.Errorf("download %s: %w", r, err)
		}
		fmt.Println("saved:", path)
	}
	return nil
}

// resolutions maps the --res flag value to the resolutions to download.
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
