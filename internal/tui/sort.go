package tui

import (
	"sort"
	"strconv"
	"strings"
)

type sortMode int

const (
	sortDateDesc sortMode = iota
	sortDateAsc
	sortTitle
	sortDuration
)

func (s sortMode) Label() string {
	switch s {
	case sortDateAsc:
		return "date↑"
	case sortTitle:
		return "name"
	case sortDuration:
		return "length"
	default:
		return "date↓"
	}
}

func (s sortMode) Next() sortMode {
	return (s + 1) % 4
}

func sortRows(rows []row, mode sortMode) []row {
	var dirs, files []row
	for _, r := range rows {
		if r.kind == rowFolder {
			dirs = append(dirs, r)
		} else {
			files = append(files, r)
		}
	}
	sort.SliceStable(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].title) < strings.ToLower(dirs[j].title)
	})
	sort.SliceStable(files, func(i, j int) bool {
		a, b := files[i], files[j]
		switch mode {
		case sortDateAsc:
			return a.uploaded < b.uploaded
		case sortTitle:
			return strings.ToLower(a.title) < strings.ToLower(b.title)
		case sortDuration:
			return durationSecs(a.length) < durationSecs(b.length)
		default:
			return a.uploaded > b.uploaded
		}
	})
	return append(dirs, files...)
}

func durationSecs(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
