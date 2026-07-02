# yt-downloader

A small, dependency-free Go CLI for downloading YouTube video thumbnails.

## Build

```sh
go build ./cmd/yt-downloader
```

## Usage

```sh
yt-downloader [flags] <url-or-id>
```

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
yt-downloader https://youtu.be/dQw4w9WgXcQ

# All resolutions into a custom directory
yt-downloader --res all --out ./thumbs https://youtu.be/dQw4w9WgXcQ
```

## Test

```sh
go test ./...
```
