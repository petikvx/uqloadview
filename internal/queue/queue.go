package queue

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"uqloadview/internal/api"
	"uqloadview/internal/download"
	"uqloadview/internal/index"
	"uqloadview/internal/upload"
)

type Status string

const (
	StatusQueued  Status = "queued"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusError   Status = "error"
)

type Kind string

const (
	KindDownload Kind = "download"
	KindUpload   Kind = "upload"
	KindURL      Kind = "url"
)

type Job struct {
	ID      int
	Kind    Kind
	Code    string
	Title   string
	URL     string
	Format  string
	Referer string
	OutDir  string
	YTDLP   string

	LocalPath string
	FldID     string
	Key       string
	BaseURL   string
	Tags      string

	Status  Status
	Percent float64
	Speed   string
	ETA     string
	Line    string
	Err     string
	Path    string
}

type Manager struct {
	mu      sync.Mutex
	jobs    []*Job
	nextID  int
	idx     *index.Store
	cancels map[int]context.CancelFunc
	busyDL  bool
	busyUL  bool
	busyURL bool
}

func New(idx *index.Store) *Manager {
	return &Manager{idx: idx, nextID: 1, cancels: map[int]context.CancelFunc{}}
}

func (m *Manager) Enqueue(j Job) *Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j.Kind == "" {
		j.Kind = KindDownload
	}
	for _, ex := range m.jobs {
		if ex.Status != StatusQueued && ex.Status != StatusRunning {
			continue
		}
		switch j.Kind {
		case KindUpload:
			if ex.Kind == KindUpload && ex.LocalPath == j.LocalPath {
				return ex
			}
		case KindURL:
			if ex.Kind == KindURL && ex.URL == j.URL {
				return ex
			}
		default:
			if ex.Kind == KindDownload && ex.Code == j.Code && j.Code != "" {
				return ex
			}
		}
	}
	j.ID = m.nextID
	m.nextID++
	j.Status = StatusQueued
	cp := j
	m.jobs = append(m.jobs, &cp)
	go m.pump()
	return &cp
}

func (m *Manager) Snapshot() []Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Job, len(m.jobs))
	for i, j := range m.jobs {
		out[i] = *j
	}
	return out
}

func (m *Manager) Summary() string {
	jobs := m.Snapshot()
	var parts []string
	var queued, done, failed int
	for _, j := range jobs {
		switch j.Status {
		case StatusRunning:
			parts = append(parts, formatRunning(j))
		case StatusQueued:
			queued++
		case StatusDone:
			done++
		case StatusError:
			failed++
		}
	}
	if len(parts) == 0 && queued == 0 && done == 0 && failed == 0 {
		return ""
	}
	if len(parts) > 0 {
		s := strings.Join(parts, "  ·  ")
		if queued > 0 {
			s += fmt.Sprintf("  ·  %d queued", queued)
		}
		return s
	}
	if queued > 0 {
		return fmt.Sprintf("%d queued", queued)
	}
	s := fmt.Sprintf("%d done", done)
	if failed > 0 {
		s += fmt.Sprintf("  ·  %d failed", failed)
	}
	return s
}

func formatRunning(j Job) string {
	prefix := "DL"
	switch j.Kind {
	case KindUpload:
		prefix = "UL"
	case KindURL:
		prefix = "URL"
	}
	s := fmt.Sprintf("%s %s  %.0f%%", prefix, trunc(j.Title, 22), j.Percent)
	if j.Speed != "" {
		s += "  " + j.Speed
	}
	if j.ETA != "" {
		s += "  ETA " + j.ETA
	}
	return s
}

func (m *Manager) Cancel(id int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.cancels[id]; ok {
		c()
		return
	}
	for _, j := range m.jobs {
		if j.ID == id && j.Status == StatusQueued {
			j.Status = StatusError
			j.Err = "cancelled"
			return
		}
	}
}

func (m *Manager) CancelRunning() {
	m.mu.Lock()
	var fns []context.CancelFunc
	for _, c := range m.cancels {
		fns = append(fns, c)
	}
	m.mu.Unlock()
	for _, c := range fns {
		c()
	}
}

func (m *Manager) pump() {
	m.startLane(KindDownload)
	m.startLane(KindUpload)
	m.startLane(KindURL)
}

func (m *Manager) startLane(kind Kind) {
	m.mu.Lock()
	switch kind {
	case KindDownload:
		if m.busyDL {
			m.mu.Unlock()
			return
		}
	case KindUpload:
		if m.busyUL {
			m.mu.Unlock()
			return
		}
	case KindURL:
		if m.busyURL {
			m.mu.Unlock()
			return
		}
	}
	var next *Job
	for _, j := range m.jobs {
		if j.Status != StatusQueued {
			continue
		}
		if j.Kind == kind || (kind == KindDownload && j.Kind == "") {
			next = j
			break
		}
	}
	if next == nil {
		m.mu.Unlock()
		return
	}
	switch kind {
	case KindDownload:
		m.busyDL = true
	case KindUpload:
		m.busyUL = true
	case KindURL:
		m.busyURL = true
	}
	next.Status = StatusRunning
	ctx, cancel := context.WithCancel(context.Background())
	m.cancels[next.ID] = cancel
	job := next
	m.mu.Unlock()

	go func() {
		err := m.run(ctx, job)
		m.mu.Lock()
		delete(m.cancels, job.ID)
		switch kind {
		case KindDownload:
			m.busyDL = false
		case KindUpload:
			m.busyUL = false
		case KindURL:
			m.busyURL = false
		}
		if err != nil {
			if ctx.Err() != nil {
				job.Status = StatusError
				job.Err = "cancelled"
			} else {
				job.Status = StatusError
				job.Err = err.Error()
			}
		} else {
			job.Status = StatusDone
			job.Percent = 100
		}
		m.mu.Unlock()
		m.pump()
	}()
}

func (m *Manager) run(ctx context.Context, job *Job) error {
	switch job.Kind {
	case KindUpload:
		client := api.New(job.BaseURL, job.Key)
		res, err := upload.File(ctx, client, upload.Options{
			Path:  job.LocalPath,
			Title: job.Title,
			FldID: job.FldID,
			Tags:  job.Tags,
		}, func(p upload.Progress) {
			m.mu.Lock()
			job.Percent = p.Percent
			job.Speed = p.Speed
			job.ETA = p.ETA
			job.Line = p.Line
			m.mu.Unlock()
		})
		if err != nil {
			return err
		}
		m.mu.Lock()
		job.Code = res.FileCode
		job.Line = "uploaded " + res.FileCode
		m.mu.Unlock()
		return nil
	case KindURL:
		client := api.New(job.BaseURL, job.Key)
		res, err := client.UploadByURL(ctx, job.URL, job.FldID, job.Tags)
		if err != nil {
			return err
		}
		code := ""
		if res != nil {
			code = res.FileCode
		}
		m.mu.Lock()
		job.Code = code
		job.Line = "remote pending " + code
		m.mu.Unlock()
		return upload.WaitRemote(ctx, client, code, job.URL, func(p upload.RemoteProgress) {
			m.mu.Lock()
			if p.Percent >= 0 {
				job.Percent = p.Percent
			}
			if p.Code != "" {
				job.Code = p.Code
			}
			job.Line = p.Line
			m.mu.Unlock()
		})
	default:
		err := download.Run(ctx, download.Options{
			YTDLPPath: job.YTDLP,
			OutputDir: job.OutDir,
			URL:       job.URL,
			Referer:   job.Referer,
			Title:     job.Title,
			FileCode:  job.Code,
			Format:    job.Format,
			Continue:  true,
		}, func(p download.Progress) {
			m.mu.Lock()
			if p.Percent >= 0 {
				job.Percent = p.Percent
			}
			if p.Speed != "" {
				job.Speed = p.Speed
			}
			if p.ETA != "" {
				job.ETA = p.ETA
			}
			if p.Line != "" {
				job.Line = p.Line
			}
			m.mu.Unlock()
		})
		if err != nil {
			return err
		}
		m.mu.Lock()
		job.Path = findOutput(job.OutDir, job.Code, job.Title)
		if m.idx != nil && job.Path != "" {
			st, _ := os.Stat(job.Path)
			var n int64
			if st != nil {
				n = st.Size()
			}
			m.idx.Put(index.Record{
				Code:     job.Code,
				Path:     job.Path,
				Complete: true,
				Bytes:    n,
				Updated:  time.Now(),
			})
		}
		m.mu.Unlock()
		return nil
	}
}

func findOutput(dir, code, title string) string {
	if dir == "" {
		return ""
	}
	if title != "" {
		if p := download.OutputPath(dir, title); p != "" {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	if code == "" {
		return ""
	}
	matches := filepathGlob(dir, code)
	for _, p := range matches {
		if strings.HasSuffix(p, ".part") {
			continue
		}
		return p
	}
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
