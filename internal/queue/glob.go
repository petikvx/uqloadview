package queue

import (
	"os"
	"path/filepath"
	"strings"
)

func filepathGlob(dir, code string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	needle := "[" + code + "]"
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.Contains(e.Name(), needle) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}
