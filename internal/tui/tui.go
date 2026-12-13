package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"uqloadview/internal/api"
	"uqloadview/internal/config"
	"uqloadview/internal/download"
	"uqloadview/internal/index"
	"uqloadview/internal/queue"
	"uqloadview/internal/rename"
	"uqloadview/internal/upload"
)

type screen int

const (
	screenSetup screen = iota
	screenList
	screenDetail
	screenFormats
	screenDownload
	screenEdit
	screenConfirm
	screenQueue
)

type confirmOp int

const (
	confirmOpDelete confirmOp = iota
	confirmOpDotify
)

type editKind int

const (
	editRenameFile editKind = iota
	editRenameFolder
	editCreateFolder
	editUpload
)

type rowKind int

const (
	rowFolder rowKind = iota
	rowFile
)

type row struct {
	kind     rowKind
	title    string
	id       string
	code     string
	link     string
	length   string
	views    string
	uploaded string
}

type parent struct {
	id   string
	name string
}

type model struct {
	cfg    *config.Config
	client *api.Client
	idx    *index.Store
	queue  *queue.Manager
	width  int
	height int

	screen screen
	spin   spinner.Model
	input  textinput.Model
	prog   progress.Model
	vp     viewport.Model

	loading bool
	status  string
	err     string

	account   *api.AccountInfo
	rows      []row
	cursor    int
	stack     []parent
	page      int
	pages     int
	search    string
	searching bool
	sort      sortMode
	moveCode  string
	moveTitle string

	detail      *api.FileInfo
	editKind    editKind
	editCode    string
	editBack    screen
	confirmFile bool
	confirmID   string
	confirmName string
	confirmBack screen
	confirmOp   confirmOp

	dlCancel context.CancelFunc
	dlPct    float64
	dlLog    []string
	dlDone   bool
	dlErr    string
	dlCh     <-chan download.Progress
	dlURL    string

	dlCode        string
	dlTitle       string
	dlVideos      []download.Format
	dlAudios      []download.Format
	dlFmtStep     int // 0 video, 1 audio
	dlFmtCursor   int
	dlPickedVideo string
	dlPickedAudio string

	qcursor int
}

func Run(cfg *config.Config) error {
	m := newModel(cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func newModel(cfg *config.Config) model {
	ti := textinput.New()
	ti.Placeholder = "search title"
	ti.EchoMode = textinput.EchoNormal
	ti.Width = 40

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

	pr := progress.New(progress.WithDefaultGradient())
	pr.Width = 40

	idx, _ := index.Open()
	if idx != nil {
		idx.ScanDir(cfg.DownloadDir)
	}
	m := model{
		cfg:    cfg,
		idx:    idx,
		queue:  queue.New(idx),
		spin:   sp,
		input:  ti,
		prog:   pr,
		stack:  []parent{{id: "0", name: "Root"}},
		page:   1,
		screen: screenList,
		vp:     viewport.New(80, 20),
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		m.screen = screenSetup
		m.status = "Paste your UQload API key and press Enter"
		m.input.Placeholder = "API key"
		m.input.EchoMode = textinput.EchoPassword
		m.input.EchoCharacter = '•'
		m.input.Focus()
	} else {
		m.client = api.New(cfg.BaseURL, cfg.APIKey)
		m.loading = true
		m.input.Blur()
	}
	return m
}

func (m model) Init() tea.Cmd {
	if m.screen == screenSetup {
		return tea.Batch(m.spin.Tick, doTick())
	}
	return tea.Batch(m.spin.Tick, doTick(), m.loadList())
}

func (m model) currentFolder() string {
	return m.stack[len(m.stack)-1].id
}

type listMsg struct {
	account *api.AccountInfo
	rows    []row
	pages   int
	err     error
}

type detailMsg struct {
	info *api.FileInfo
	err  error
}

type doneMsg struct{ err error }

type progressMsg download.Progress

type formatsMsg struct {
	code, title, media string
	video, audio       []download.Format
	err                error
}

type tickMsg struct{}

type yankMsg struct {
	text, what string
	err        error
}

func doTick() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m model) loadList() tea.Cmd {
	client := m.client
	fld := m.currentFolder()
	search := m.search
	page := m.page
	searching := m.searching
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		acc, _ := client.AccountInfo(ctx)
		var rows []row
		pages := 1
		if searching && search != "" {
			res, err := client.FileList(ctx, api.FileListParams{
				Title:   search,
				Page:    page,
				PerPage: 40,
			})
			if err != nil {
				return listMsg{account: acc, err: err}
			}
			for _, f := range res.Files {
				rows = append(rows, fileRow(f))
			}
			pages = res.Pages.Int()
			if pages < 1 {
				pages = 1
			}
			return listMsg{account: acc, rows: rows, pages: pages}
		}
		res, err := client.FolderList(ctx, fld, true)
		if err != nil {
			return listMsg{account: acc, err: err}
		}
		for _, d := range res.Folders {
			rows = append(rows, row{
				kind:  rowFolder,
				title: d.Name,
				id:    d.FldID.String(),
				code:  d.Code,
			})
		}
		for _, f := range res.Files {
			rows = append(rows, fileRow(f))
		}
		return listMsg{account: acc, rows: rows, pages: 1}
	}
}

func fileRow(f api.FileListItem) row {
	return row{
		kind:     rowFile,
		title:    f.Title,
		id:       f.FldID.String(),
		code:     f.FileCode,
		link:     f.Link,
		length:   f.Length.String(),
		views:    f.Views.String(),
		uploaded: f.Uploaded,
	}
}

func (m model) loadDetail(code string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		infos, err := client.FileInfo(ctx, code)
		if err != nil {
			return detailMsg{err: err}
		}
		if len(infos) == 0 {
			return detailMsg{err: fmt.Errorf("empty response")}
		}
		return detailMsg{info: &infos[0]}
	}
}

func (m model) saveKey(key string) tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		cfg.APIKey = key
		if err := cfg.Save(); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{}
	}
}

func (m model) prepareFormats(code string) (model, tea.Cmd) {
	cfg := m.cfg
	client := m.client
	m.dlCode = code
	m.dlURL = "listing formats…"
	m.loading = true
	m.err = ""
	m.screen = screenFormats
	m.dlFmtStep = 0
	m.dlFmtCursor = 0
	m.dlVideos = nil
	m.dlAudios = nil
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		media, title, err := download.MediaForFile(ctx, client, code, "", false)
		if err != nil {
			return formatsMsg{code: code, err: err}
		}
		fs, err := download.ListFormats(ctx, cfg.YTDLPPath, media, download.RefererFor(code))
		if err != nil {
			return formatsMsg{code: code, title: title, media: media, err: err}
		}
		v, a := download.SplitFormats(fs)
		return formatsMsg{code: code, title: title, media: media, video: v, audio: a}
	}
}

func (m model) enqueueDownload(format string) (model, tea.Cmd) {
	note := "queued"
	if m.idx != nil && m.idx.IsComplete(m.dlCode) {
		note = "queued (resume)"
	}
	m.queue.Enqueue(queue.Job{
		Kind:    queue.KindDownload,
		Code:    m.dlCode,
		Title:   m.dlTitle,
		URL:     m.dlURL,
		Format:  format,
		Referer: download.RefererFor(m.dlCode),
		OutDir:  m.cfg.DownloadDir,
		YTDLP:   m.cfg.YTDLPPath,
	})
	m.screen = screenList
	m.loading = false
	m.status = note + " " + m.dlTitle
	return m, nil
}

func listenDL(ch <-chan download.Progress) tea.Cmd {
	return func() tea.Msg {
		p, ok := <-ch
		if !ok {
			return progressMsg{Done: true, Percent: 100}
		}
		return progressMsg(p)
	}
}

func (m model) deleteFile(code string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return doneMsg{err: client.FileDelete(ctx, code)}
	}
}

func (m model) deleteFolder(id string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return doneMsg{err: client.FolderDelete(ctx, id)}
	}
}

func (m model) editFile(code, title string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return doneMsg{err: client.FileEdit(ctx, code, api.FileEditParams{Title: title})}
	}
}

func (m model) renameFolder(id, name string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return doneMsg{err: client.FolderEdit(ctx, id, name, "", "")}
	}
}

func (m model) createFolder(name string) tea.Cmd {
	client := m.client
	parent := m.currentFolder()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := client.FolderCreate(ctx, name, parent, "")
		return doneMsg{err: err}
	}
}

func (m model) moveFileTo(code, fld string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return doneMsg{err: client.FileEdit(ctx, code, api.FileEditParams{FldID: fld})}
	}
}

func (m model) submitUpload(raw string) (model, tea.Cmd) {
	paths, err := upload.Expand(raw)
	if err != nil {
		m.err = err.Error()
		m.loading = false
		return m, nil
	}
	fld := m.currentFolder()
	base := queue.Job{
		FldID:   fld,
		Key:     m.cfg.APIKey,
		BaseURL: m.cfg.BaseURL,
	}
	n := 0
	for _, p := range paths {
		job := base
		if upload.IsRemoteURL(p) {
			job.Kind = queue.KindURL
			job.URL = p
			job.Title = p
		} else {
			job.Kind = queue.KindUpload
			job.LocalPath = p
			job.Title = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		}
		m.queue.Enqueue(job)
		n++
	}
	m.input.Blur()
	m.screen = screenList
	m.loading = false
	m.err = ""
	if n == 1 && upload.IsRemoteURL(paths[0]) {
		m.status = "queued remote upload"
	} else if n == 1 {
		m.status = "queued upload " + filepath.Base(paths[0])
	} else {
		m.status = fmt.Sprintf("queued %d uploads", n)
	}
	return m, nil
}

type dotifyMsg struct {
	count int
	err   error
}

func (m model) dotifyFolderHere() tea.Cmd {
	client := m.client
	fld := m.currentFolder()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		changes, err := rename.DotifyFolder(ctx, client, fld, false, false)
		if err != nil {
			return dotifyMsg{err: err}
		}
		return dotifyMsg{count: len(changes)}
	}
}

func (m model) dotifyOneFile(code string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		ch, err := rename.DotifyFile(ctx, client, code, false)
		if err != nil {
			return dotifyMsg{err: err}
		}
		n := 0
		if ch != nil {
			n = 1
		}
		return dotifyMsg{count: n}
	}
}

func (m model) yankHLS(code string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		u, err := download.HLSFromPage(ctx, code, "")
		if err != nil {
			return yankMsg{err: err}
		}
		return yankMsg{text: u, what: "hls"}
	}
}
