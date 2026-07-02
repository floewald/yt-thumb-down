package main

import (
	"testing"

	"github.com/floewald/yt-downloader/internal/thumbnail"
)

func TestResolutions(t *testing.T) {
	tests := []struct {
		in      string
		want    []thumbnail.Resolution
		wantErr bool
	}{
		{"maxres", []thumbnail.Resolution{thumbnail.MaxRes}, false},
		{"hq", []thumbnail.Resolution{thumbnail.HQ}, false},
		{"all", thumbnail.All(), false},
		{"bogus", nil, true},
	}
	for _, tt := range tests {
		got, err := resolutions(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("resolutions(%q) want error", tt.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("resolutions(%q) unexpected error: %v", tt.in, err)
		}
		if len(got) != len(tt.want) {
			t.Fatalf("resolutions(%q) len = %d, want %d", tt.in, len(got), len(tt.want))
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("resolutions(%q)[%d] = %v, want %v", tt.in, i, got[i], tt.want[i])
			}
		}
	}
}
