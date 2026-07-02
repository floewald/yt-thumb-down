# yt-thumb-down

A small, dependency-free Go CLI for downloading YouTube video thumbnails.

## Prerequisites

- Go 1.21+ (`go version` to check; install with `brew install go`)

## Quick start

The fastest way to try it — `go run` compiles and runs in one step, no binary to manage:

```sh
go run ./cmd/yt-thumb-down https://youtu.be/dQw4w9WgXcQ
```

That saves a thumbnail under `./out/`. That's it.

## Build a binary

When you want a reusable executable instead of `go run`:

```sh
go build ./cmd/yt-thumb-down    # produces ./yt-thumb-down in the current dir
./yt-thumb-down <url-or-id>     # run it (note the ./ — it's a local file)
```

To run it from anywhere as just `yt-thumb-down`, move it onto your PATH, e.g.
`go install ./cmd/yt-thumb-down` (installs to `$(go env GOPATH)/bin`).

## Usage

```sh
yt-thumb-down [flags] <url-or-id>      # or: go run ./cmd/yt-thumb-down [flags] <url-or-id>
```

Run with no arguments (or a bad one) to print the built-in help.

Accepts any common YouTube URL form or a bare 11-character video ID:

- `https://www.youtube.com/watch?v=dQw4w9WgXcQ` (extra params like `&t=30s` are fine)
- `https://youtu.be/dQw4w9WgXcQ`
- `https://youtube.com/shorts/dQw4w9WgXcQ`
- `https://www.youtube.com/embed/dQw4w9WgXcQ`
- `dQw4w9WgXcQ`

### Flags

| Flag    | Default   | Description                              |
| ------- | --------- | ---------------------------------------- |
| `--out` | `./out`   | Output directory                         |
| `--res` | `maxres`  | `maxres`, `hq`, `sd`, `mq`, or `all`     |

Thumbnails are written to `<out>/<videoID>/<resolution>default.jpg`.

If `maxres` is requested but unavailable, it falls back to `hq`.

### Examples

```sh
# Highest resolution (falls back to hq if unavailable)
yt-thumb-down https://youtu.be/dQw4w9WgXcQ

# All resolutions into a custom directory
yt-thumb-down --res all --out ./thumbs https://youtu.be/dQw4w9WgXcQ
```

## Test

```sh
go test ./...
```
