package upload

import (
	"context"
	"fmt"
	"strings"
	"time"

	"uqloadview/internal/api"
)

type RemoteProgress struct {
	Status  string
	Percent float64
	Code    string
	Line    string
}

func MatchURLUpload(items []api.URLUpload, fileCode, remoteURL string) (api.URLUpload, bool) {
	fileCode = strings.TrimSpace(fileCode)
	remoteURL = strings.TrimSpace(remoteURL)
	if fileCode != "" {
		for _, u := range items {
			if strings.TrimSpace(u.FileCode) == fileCode {
				return u, true
			}
		}
	}
	if remoteURL != "" {
		for _, u := range items {
			if strings.TrimSpace(u.RemoteURL) == remoteURL {
				return u, true
			}
		}
	}
	return api.URLUpload{}, false
}

func InterpretRemote(status string, progress int) (done, fail bool) {
	u := strings.ToUpper(strings.TrimSpace(status))
	if strings.Contains(u, "FAIL") || strings.Contains(u, "ERROR") {
		return false, true
	}
	if progress >= 100 {
		return true, false
	}
	switch u {
	case "OK", "DONE", "FINISHED", "COMPLETE", "COMPLETED", "SUCCESS":
		return true, false
	}
	return false, false
}

// WaitRemote polls file/url_uploads until the transfer leaves Uqload's queue.
func WaitRemote(ctx context.Context, client *api.Client, fileCode, remoteURL string, onProgress func(RemoteProgress)) error {
	if onProgress == nil {
		onProgress = func(RemoteProgress) {}
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Hour)
	defer cancel()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	seen := false
	misses := 0
	poll := func() error {
		items, err := client.URLUploads(ctx)
		if err != nil {
			return nil
		}
		item, ok := MatchURLUpload(items, fileCode, remoteURL)
		if !ok {
			misses++
			if seen && misses >= 2 {
				onProgress(RemoteProgress{Status: "done", Percent: 100, Code: fileCode, Line: "remote upload done"})
				return errRemoteDone
			}
			return nil
		}
		seen = true
		misses = 0
		if item.FileCode != "" {
			fileCode = item.FileCode
		}
		pct := float64(item.Progress.Int())
		onProgress(RemoteProgress{
			Status:  item.Status,
			Percent: pct,
			Code:    fileCode,
			Line:    fmt.Sprintf("%s %d%%", item.Status, item.Progress.Int()),
		})
		done, fail := InterpretRemote(item.Status, item.Progress.Int())
		if fail {
			return fmt.Errorf("remote upload %s", item.Status)
		}
		if done {
			return errRemoteDone
		}
		return nil
	}
	if err := poll(); err == errRemoteDone {
		return nil
	} else if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := poll(); err == errRemoteDone {
				return nil
			} else if err != nil {
				return err
			}
		}
	}
}

var errRemoteDone = fmt.Errorf("remote done")
