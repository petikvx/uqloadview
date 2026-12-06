package upload

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"uqloadview/internal/api"
)

type Progress struct {
	Percent float64
	Sent    int64
	Total   int64
	Speed   string
	ETA     string
	Line    string
}

type Options struct {
	Path   string
	Title  string
	FldID  string
	Tags   string
	Public string
}

func File(ctx context.Context, client *api.Client, opt Options, onProgress func(Progress)) (api.UploadFile, error) {
	var empty api.UploadFile
	st, err := os.Stat(opt.Path)
	if err != nil {
		return empty, err
	}
	if st.IsDir() {
		return empty, fmt.Errorf("not a file: %s", opt.Path)
	}
	server, err := client.UploadServer(ctx)
	if err != nil {
		return empty, fmt.Errorf("upload server: %w", err)
	}
	if server == "" {
		return empty, fmt.Errorf("empty upload server")
	}

	f, err := os.Open(opt.Path)
	if err != nil {
		return empty, err
	}
	defer f.Close()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	errCh := make(chan error, 1)
	ctr := &counter{total: st.Size(), t0: time.Now(), last: time.Now(), cb: onProgress}

	go func() {
		defer pw.Close()
		write := func() error {
			if err := mw.WriteField("key", client.Key); err != nil {
				return err
			}
			title := opt.Title
			if title == "" {
				title = strings.TrimSuffix(filepath.Base(opt.Path), filepath.Ext(opt.Path))
			}
			if title != "" {
				if err := mw.WriteField("file_title", title); err != nil {
					return err
				}
			}
			if opt.FldID != "" {
				if err := mw.WriteField("fld_id", opt.FldID); err != nil {
					return err
				}
			}
			if opt.Tags != "" {
				if err := mw.WriteField("tags", opt.Tags); err != nil {
					return err
				}
			}
			if opt.Public != "" {
				if err := mw.WriteField("file_public", opt.Public); err != nil {
					return err
				}
			}
			part, err := mw.CreateFormFile("file", filepath.Base(opt.Path))
			if err != nil {
				return err
			}
			if _, err := io.Copy(part, io.TeeReader(f, ctr)); err != nil {
				return err
			}
			return mw.Close()
		}
		errCh <- write()
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server, pr)
	if err != nil {
		_ = pw.CloseWithError(err)
		return empty, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("User-Agent", "uqloadview/1.0")

	httpClient := &http.Client{Timeout: 0}
	resp, err := httpClient.Do(req)
	writeErr := <-errCh
	if err != nil {
		return empty, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return empty, err
	}
	if writeErr != nil && ctx.Err() == nil {
		return empty, writeErr
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return empty, fmt.Errorf("upload http %d: %s", resp.StatusCode, truncate(string(body), 200))
	}

	var out struct {
		Msg    string           `json:"msg"`
		Status int              `json:"status"`
		Files  []api.UploadFile `json:"files"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return empty, fmt.Errorf("decode upload: %w (%s)", err, truncate(string(body), 200))
	}
	if out.Status != 0 && out.Status != 200 {
		return empty, fmt.Errorf("upload: %s (status %d)", out.Msg, out.Status)
	}
	if len(out.Files) == 0 {
		return empty, fmt.Errorf("upload: empty files in response")
	}
	if onProgress != nil {
		onProgress(Progress{Percent: 100, Sent: st.Size(), Total: st.Size(), Line: "uploaded " + out.Files[0].FileCode})
	}
	return out.Files[0], nil
}

type counter struct {
	n, total int64
	t0, last time.Time
	lastN    int64
	cb       func(Progress)
}

func (c *counter) Write(p []byte) (int, error) {
	n := len(p)
	atomic.AddInt64(&c.n, int64(n))
	now := time.Now()
	if c.cb != nil && (now.Sub(c.last) > 200*time.Millisecond) {
		sent := atomic.LoadInt64(&c.n)
		pct := 0.0
		if c.total > 0 {
			pct = float64(sent) * 100 / float64(c.total)
		}
		elapsed := now.Sub(c.last).Seconds()
		speed := ""
		eta := ""
		if elapsed > 0 {
			bps := float64(sent-c.lastN) / elapsed
			speed = formatRate(bps)
			if bps > 0 && c.total > sent {
				eta = formatETA(float64(c.total-sent) / bps)
			}
		}
		c.cb(Progress{
			Percent: pct,
			Sent:    sent,
			Total:   c.total,
			Speed:   speed,
			ETA:     eta,
			Line:    fmt.Sprintf("upload %.1f%% %s", pct, speed),
		})
		c.last = now
		c.lastN = sent
	}
	return n, nil
}

func formatRate(bps float64) string {
	switch {
	case bps >= 1024*1024:
		return fmt.Sprintf("%.2fMiB/s", bps/(1024*1024))
	case bps >= 1024:
		return fmt.Sprintf("%.0fKiB/s", bps/1024)
	default:
		return fmt.Sprintf("%.0fB/s", bps)
	}
}

func formatETA(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	s := int(sec + 0.5)
	h := s / 3600
	m := (s % 3600) / 60
	ss := s % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, ss)
	}
	return fmt.Sprintf("%02d:%02d", m, ss)
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
