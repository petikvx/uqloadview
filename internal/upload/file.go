package upload

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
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

	title := opt.Title
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(opt.Path), filepath.Ext(opt.Path))
	}
	form, err := buildMultipartForm(multipartFields{
		Key:    client.Key,
		Title:  title,
		FldID:  opt.FldID,
		Tags:   opt.Tags,
		Public: opt.Public,
	}, filepath.Base(opt.Path), st.Size())
	if err != nil {
		return empty, err
	}
	ctr := &counter{total: st.Size(), t0: time.Now(), last: time.Now(), cb: onProgress}
	body := io.MultiReader(bytes.NewReader(form.prefix), io.TeeReader(f, ctr), bytes.NewReader(form.suffix))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server, body)
	if err != nil {
		return empty, err
	}
	req.ContentLength = form.contentLen
	req.Header.Set("Content-Type", form.contentType)
	req.Header.Set("User-Agent", "uqloadview/1.0")

	httpClient := &http.Client{Timeout: 0}
	resp, err := httpClient.Do(req)
	if err != nil {
		return empty, err
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return empty, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return empty, fmt.Errorf("upload http %d: %s", resp.StatusCode, truncate(string(bodyBytes), 200))
	}

	var out struct {
		Msg    string           `json:"msg"`
		Status int              `json:"status"`
		Files  []api.UploadFile `json:"files"`
	}
	if err := json.Unmarshal(bodyBytes, &out); err != nil {
		return empty, fmt.Errorf("decode upload: %w (%s)", err, truncate(string(bodyBytes), 200))
	}
	if out.Status != 0 && out.Status != 200 {
		return empty, fmt.Errorf("upload: %s (status %d)", out.Msg, out.Status)
	}
	if len(out.Files) == 0 {
		return empty, fmt.Errorf("upload: empty files in response")
	}
	res := out.Files[0]
	if res.FileCode == "" || (res.Status != "" && !strings.EqualFold(res.Status, "OK")) {
		msg := res.Status
		if msg == "" {
			msg = out.Msg
		}
		return empty, fmt.Errorf("upload rejected: %s", msg)
	}
	if onProgress != nil {
		onProgress(Progress{Percent: 100, Sent: st.Size(), Total: st.Size(), Line: "uploaded " + res.FileCode})
	}
	return res, nil
}

type multipartFields struct {
	Key    string
	Title  string
	FldID  string
	Tags   string
	Public string
}

type multipartForm struct {
	contentType string
	prefix      []byte
	suffix      []byte
	contentLen  int64
}

func buildMultipartForm(fields multipartFields, filename string, fileSize int64) (multipartForm, error) {
	var empty multipartForm
	var rnd [12]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return empty, err
	}
	boundary := "----uqloadview" + hex.EncodeToString(rnd[:])
	var b bytes.Buffer
	writeField := func(name, value string) {
		if value == "" {
			return
		}
		fmt.Fprintf(&b, "--%s\r\n", boundary)
		fmt.Fprintf(&b, "Content-Disposition: form-data; name=%q\r\n\r\n", name)
		b.WriteString(value)
		b.WriteString("\r\n")
	}
	writeField("key", fields.Key)
	writeField("file_title", fields.Title)
	writeField("fld_id", fields.FldID)
	writeField("tags", fields.Tags)
	writeField("file_public", fields.Public)

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	fmt.Fprintf(&b, "Content-Disposition: form-data; name=\"file\"; filename=\"%s\"\r\n", escapeQuotes(filename))
	b.WriteString("Content-Type: application/octet-stream\r\n\r\n")

	prefix := append([]byte(nil), b.Bytes()...)
	suffix := []byte(fmt.Sprintf("\r\n--%s--\r\n", boundary))
	return multipartForm{
		contentType: "multipart/form-data; boundary=" + boundary,
		prefix:      prefix,
		suffix:      suffix,
		contentLen:  int64(len(prefix)) + fileSize + int64(len(suffix)),
	}, nil
}

func escapeQuotes(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(s)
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
