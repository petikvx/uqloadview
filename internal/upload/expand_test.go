package upload

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandFileAndGlob(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "a.mkv"), "x")
	mustWrite(t, filepath.Join(dir, "b.mp4"), "x")
	mustWrite(t, filepath.Join(dir, "note.txt"), "x")

	one, err := Expand(filepath.Join(dir, "note.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || filepath.Base(one[0]) != "note.txt" {
		t.Fatalf("exact file: %v", one)
	}

	got, err := Expand(filepath.Join(dir, "*.mkv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || filepath.Base(got[0]) != "a.mkv" {
		t.Fatalf("glob: %v", got)
	}

	all, err := Expand(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("dir videos: %v", all)
	}
}

func TestExpandURL(t *testing.T) {
	u := "https://example.com/film.mp4"
	got, err := Expand(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != u {
		t.Fatalf("url: %v", got)
	}
}

func TestIsRemoteURL(t *testing.T) {
	if !IsRemoteURL("HTTPS://x") || IsRemoteURL("/tmp/a.mkv") {
		t.Fatal("url detect")
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
