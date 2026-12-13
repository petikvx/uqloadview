package rename

import (
	"context"
	"strings"

	"uqloadview/internal/api"
)

// UnderscoresToDots replaces every '_' with '.'.
func UnderscoresToDots(s string) string {
	return strings.ReplaceAll(s, "_", ".")
}

// DotifyChange is a planned or applied title change.
type DotifyChange struct {
	Code string
	Old  string
	New  string
	Kind string // "file" or "folder"
}

// DotifyFolder renames files (and optionally subfolders) in one folder.
func DotifyFolder(ctx context.Context, client *api.Client, fldID string, includeFolders, dryRun bool) ([]DotifyChange, error) {
	res, err := client.FolderList(ctx, fldID, true)
	if err != nil {
		return nil, err
	}
	var out []DotifyChange
	for _, f := range res.Files {
		newTitle := UnderscoresToDots(f.Title)
		if newTitle == f.Title {
			continue
		}
		ch := DotifyChange{Code: f.FileCode, Old: f.Title, New: newTitle, Kind: "file"}
		out = append(out, ch)
		if dryRun {
			continue
		}
		if err := client.FileEdit(ctx, f.FileCode, api.FileEditParams{Title: newTitle}); err != nil {
			return out, err
		}
	}
	if includeFolders {
		for _, d := range res.Folders {
			newName := UnderscoresToDots(d.Name)
			if newName == d.Name {
				continue
			}
			id := d.FldID.String()
			ch := DotifyChange{Code: id, Old: d.Name, New: newName, Kind: "folder"}
			out = append(out, ch)
			if dryRun {
				continue
			}
			if err := client.FolderEdit(ctx, id, newName, "", ""); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

// DotifyFile renames one file by code.
func DotifyFile(ctx context.Context, client *api.Client, code string, dryRun bool) (*DotifyChange, error) {
	infos, err := client.FileInfo(ctx, code)
	if err != nil {
		return nil, err
	}
	if len(infos) == 0 {
		return nil, nil
	}
	f := infos[0]
	newTitle := UnderscoresToDots(f.FileTitle)
	if newTitle == f.FileTitle {
		return nil, nil
	}
	ch := &DotifyChange{Code: f.FileCode, Old: f.FileTitle, New: newTitle, Kind: "file"}
	if dryRun {
		return ch, nil
	}
	if err := client.FileEdit(ctx, code, api.FileEditParams{Title: newTitle}); err != nil {
		return nil, err
	}
	return ch, nil
}