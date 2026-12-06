package queue

import (
	"context"
	"fmt"
	"os"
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
	mu     sync.Mutex
	jobs   []*Job
	nextID int
	idx    *index.Store
	cancel context.CancelFunc
	active int
}

func New(idx *index.Store) *Manager {
	return &Manager{idx: idx, nextID: 1}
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
	var run, queued, done, failed int
	var pct float64
	var speed, eta, title string
	var kind Kind
	for _, j := range jobs {
		switch j.Status {
		case StatusRunning:
			run++
			pct = j.Percent
			speed = j.Speed
			eta = j.ETA
			title = j.Title
			kind = j.Kind
		case StatusQueued:
			queued++
		case StatusDone:
			done++
		case StatusError:
			failed++
		}
	}
	if run == 0 && queued == 0 && done == 0 && failed == 0 {
		return ""
	}
	if run > 0 {
		prefix := "DL"
		if kind == KindUpload || kind == KindURL {
			prefix = "UL"
		}
		s := fmt.Sprintf("%s %s  %.0f%%", prefix, trunc(title, 28), pct)
		if speed != "" {
			s += "  " + speed
		}
		if eta != "" {
			s += "  ETA " + eta
		}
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

func (m *Manager) CancelRunning() {
	m.mu.Lock()
	c := m.cancel
	m.mu.Unlock()
	if c != nil {
		c()
	}
}

func (m *Manager) pump() {
	m.mu.Lock()
	if m.active > 0 {
		m.mu.Unlock()
		return
	}
	var next *Job
	for _, j := range m.jobs {
		if j.Status == StatusQueued {
			next = j
			break
		}
	}
	if next == nil {
		m.mu.Unlock()
		return
	}
	m.active = 1
	next.Status = StatusRunning
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	job := next
	m.mu.Unlock()

	err := m.run(ctx, job)

	m.mu.Lock()
	m.cancel = nil
	m.active = 0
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
	go m.pump()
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
		m.mu.Lock()
		if res != nil {
			job.Code = res.FileCode
			job.Line = "remote filecode " + res.FileCode
		}
		m.mu.Unlock()
		return nil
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
		job.Path = findOutput(job.OutDir, job.Code)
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

func findOutput(dir, code string) string {
	if dir == "" || code == "" {
		return ""
	}
	matches := filepathGlob(dir, code)
	for _, p := range matches {
		if len(p) >= 5 && p[len(p)-5:] == ".part" {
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
