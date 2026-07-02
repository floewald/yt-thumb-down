package video

import "testing"

func TestParseID(t *testing.T) {
	const id = "dQw4w9WgXcQ"

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"standard watch", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", id, false},
		{"watch extra params", "https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=30s&list=PLxyz", id, false},
		{"watch no www", "https://youtube.com/watch?v=dQw4w9WgXcQ", id, false},
		{"watch http", "http://www.youtube.com/watch?v=dQw4w9WgXcQ", id, false},
		{"youtu.be short", "https://youtu.be/dQw4w9WgXcQ", id, false},
		{"youtu.be with time", "https://youtu.be/dQw4w9WgXcQ?t=30", id, false},
		{"shorts", "https://youtube.com/shorts/dQw4w9WgXcQ", id, false},
		{"shorts www", "https://www.youtube.com/shorts/dQw4w9WgXcQ", id, false},
		{"embed", "https://www.youtube.com/embed/dQw4w9WgXcQ", id, false},
		{"bare id", "dQw4w9WgXcQ", id, false},
		{"no scheme", "www.youtube.com/watch?v=dQw4w9WgXcQ", id, false},
		{"no scheme youtu.be", "youtu.be/dQw4w9WgXcQ", id, false},

		{"empty", "", "", true},
		{"too short id", "dQw4w9WgXc", "", true},
		{"too long id", "dQw4w9WgXcQQ", "", true},
		{"invalid charset", "dQw4w9WgX!Q", "", true},
		{"watch missing v", "https://www.youtube.com/watch?x=abc", "", true},
		{"garbage", "not a url at all!!!", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseID(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseID(%q) = %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseID(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("ParseID(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
