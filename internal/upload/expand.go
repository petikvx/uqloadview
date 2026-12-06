package upload

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var videoExt = map[string]bool{
	".mp4": true, ".mkv": true, ".webm": true, ".avi": true,
	".mov": true, ".m4v": true, ".ts": true, ".wmv": true,
	".flv": true, ".mpeg": true, ".mpg": true, ".ogv": true,
	".m2ts": true, ".mts": true,
}

func IsRemoteURL(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// Expand turns a path, glob, or directory into a list of files.
// An exact file is always kept (any extension). Globs and directories
// keep only common video extensions. Remote URLs are returned unchanged.
func Expand(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty path")
	}
	if IsRemoteURL(raw) {
		return []string{raw}, nil
	}
	raw = ExpandHome(raw)
	if hasMeta(raw) {
		matches, err := filepath.Glob(raw)
		if err != nil {
			return nil, err
		}
		out := filterVideos(matches)
		if len(out) == 0 {
			return nil, fmt.Errorf("no video files match %s", raw)
		}
		return out, nil
	}
	st, err := os.Stat(raw)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		out, err := listDirVideos(raw)
		if err != nil {
			return nil, err
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("no video files in %s", raw)
		}
		return out, nil
	}
	return []string{raw}, nil
}

func ExpandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func hasMeta(p string) bool {
	return strings.ContainsAny(p, `*?[`)
}

func isVideo(path string) bool {
	return videoExt[strings.ToLower(filepath.Ext(path))]
}

func filterVideos(paths []string) []string {
	var out []string
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			continue
		}
		if isVideo(p) {
			out = append(out, p)
		}
	}
	return out
}

func listDirVideos(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if isVideo(p) {
			out = append(out, p)
		}
	}
	return out, nil
}
