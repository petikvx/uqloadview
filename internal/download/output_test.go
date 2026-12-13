package download

import (
	"path/filepath"
	"testing"
)

func TestOutputBasename(t *testing.T) {
	if got := OutputBasename("Film.2024_HD"); got != "Film.2024_HD.mp4" {
		t.Fatalf("got %q", got)
	}
	if OutputBasename("  ") != "" {
		t.Fatal("empty title")
	}
	p := OutputPath("/dl", "My Show")
	if p != filepath.Join("/dl", "My Show.mp4") {
		t.Fatalf("path %q", p)
	}
}