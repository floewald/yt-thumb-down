package thumbnail

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestURL(t *testing.T) {
	tests := []struct {
		res  Resolution
		want string
	}{
		{MaxRes, "https://img.youtube.com/vi/abc/maxresdefault.jpg"},
		{HQ, "https://img.youtube.com/vi/abc/hqdefault.jpg"},
		{SD, "https://img.youtube.com/vi/abc/sddefault.jpg"},
		{MQ, "https://img.youtube.com/vi/abc/mqdefault.jpg"},
	}
	for _, tt := range tests {
		if got := URL("abc", tt.res); got != tt.want {
			t.Errorf("URL(abc, %v) = %q, want %q", tt.res, got, tt.want)
		}
	}
}

func TestParseResolution(t *testing.T) {
	tests := []struct {
		in      string
		want    Resolution
		wantErr bool
	}{
		{"maxres", MaxRes, false},
		{"hq", HQ, false},
		{"sd", SD, false},
		{"mq", MQ, false},
		{"bogus", 0, true},
	}
	for _, tt := range tests {
		got, err := ParseResolution(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseResolution(%q) want error", tt.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseResolution(%q) unexpected error: %v", tt.in, err)
		}
		if got != tt.want {
			t.Errorf("ParseResolution(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestFetch(t *testing.T) {
	const body = "jpeg-bytes"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/vi/vid/maxresdefault.jpg" {
			w.Write([]byte(body))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	data, err := Fetch(context.Background(), srv.Client(), "vid", MaxRes)
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if string(data) != body {
		t.Fatalf("Fetch = %q, want %q", data, body)
	}
}

func TestFetchNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	if _, err := Fetch(context.Background(), srv.Client(), "vid", MaxRes); err == nil {
		t.Fatal("Fetch want error on 404")
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	data := []byte("content")

	path, err := Save(dir, "vid", HQ, data)
	if err != nil {
		t.Fatalf("Save error: %v", err)
	}

	want := filepath.Join(dir, "vid", "hqdefault.jpg")
	if path != want {
		t.Fatalf("Save path = %q, want %q", path, want)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading saved file: %v", err)
	}
	if string(got) != string(data) {
		t.Fatalf("saved content = %q, want %q", got, data)
	}
}

func TestDownload(t *testing.T) {
	const body = "hq-image"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/vi/vid/sddefault.jpg" {
			w.Write([]byte(body))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	dir := t.TempDir()
	path, err := Download(context.Background(), srv.Client(), dir, "vid", SD)
	if err != nil {
		t.Fatalf("Download error: %v", err)
	}
	want := filepath.Join(dir, "vid", "sddefault.jpg")
	if path != want {
		t.Fatalf("Download path = %q, want %q", path, want)
	}
	got, _ := os.ReadFile(path)
	if string(got) != body {
		t.Fatalf("Download content = %q, want %q", got, body)
	}
}

func TestDownloadFallback(t *testing.T) {
	const body = "hq-fallback"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/vi/vid/maxresdefault.jpg":
			http.NotFound(w, r) // maxres missing
		case "/vi/vid/hqdefault.jpg":
			w.Write([]byte(body))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	old := BaseURL
	BaseURL = srv.URL
	defer func() { BaseURL = old }()

	dir := t.TempDir()
	path, err := Download(context.Background(), srv.Client(), dir, "vid", MaxRes)
	if err != nil {
		t.Fatalf("Download fallback error: %v", err)
	}
	want := filepath.Join(dir, "vid", "hqdefault.jpg")
	if path != want {
		t.Fatalf("fallback path = %q, want %q", path, want)
	}
	got, _ := os.ReadFile(path)
	if string(got) != body {
		t.Fatalf("fallback content = %q, want %q", got, body)
	}
}
