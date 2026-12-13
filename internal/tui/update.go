package tui

import (
	"strings"

	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"uqloadview/internal/api"
	"uqloadview/internal/clip"
	"uqloadview/internal/config"
	"uqloadview/internal/download"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.prog.Width = max(20, msg.Width-10)
		m.vp.Width = max(20, msg.Width-4)
		m.vp.Height = max(8, msg.Height-12)
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case progress.FrameMsg:
		prog, cmd := m.prog.Update(msg)
		if pm, ok := prog.(progress.Model); ok {
			m.prog = pm
		}
		return m, cmd

	case listMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.err = ""
		m.account = msg.account
		m.rows = sortRows(msg.rows, m.sort)
		m.pages = msg.pages
		if m.cursor >= len(m.rows) {
			m.cursor = max(0, len(m.rows)-1)
		}
		m.status = ""
		return m, nil

	case detailMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.detail = msg.info
		m.screen = screenDetail
		m.err = ""
		return m, nil

	case formatsMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err.Error()
			m.screen = screenDetail
			return m, nil
		}
		m.err = ""
		m.dlCode = msg.code
		m.dlTitle = msg.title
		m.dlURL = msg.media
		m.dlVideos = msg.video
		m.dlAudios = msg.audio
		m.dlFmtStep = 0
		m.dlFmtCursor = download.DefaultVideoIndex(msg.video)
		m.dlPickedVideo = ""
		m.dlPickedAudio = ""
		m.screen = screenFormats
		return m, nil

	case tickMsg:
		return m, doTick()

	case yankMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		if err := clip.Copy(msg.text); err != nil {
			m.err = err.Error()
			return m, nil
		}
		m.status = "copied " + msg.what
		m.err = ""
		return m, nil

	case dotifyMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.err = ""
		if msg.count == 0 {
			m.status = "no _ in titles here"
		} else {
			m.status = fmt.Sprintf("dotified %d title(s)", msg.count)
		}
		if m.screen == screenDetail && m.detail != nil {
			m.loading = true
			return m, m.loadDetail(m.detail.FileCode)
		}
		m.screen = screenList
		m.loading = true
		return m, m.loadList()

	case doneMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		if m.screen == screenSetup {
			m.client = apiClient(m.cfg)
			m.screen = screenList
			m.loading = true
			m.input.Blur()
			m.input.EchoMode = textinput.EchoNormal
			return m, m.loadList()
		}
		if m.screen == screenConfirm {
			m.screen = screenList
			m.loading = true
			m.input.Blur()
			return m, m.loadList()
		}
		if m.screen == screenEdit {
			m.input.Blur()
			switch m.editKind {
			case editCreateFolder:
				m.status = "folder created"
			case editRenameFolder:
				m.status = "folder renamed"
			default:
				m.status = "renamed"
			}
			if m.editBack == screenDetail && m.editCode != "" && m.editKind == editRenameFile {
				m.loading = true
				m.screen = screenDetail
				return m, m.loadDetail(m.editCode)
			}
			m.screen = screenList
			m.loading = true
			return m, m.loadList()
		}
		m.moveCode = ""
		m.moveTitle = ""
		m.screen = screenList
		m.loading = true
		return m, m.loadList()

	case progressMsg:
		if msg.Err != nil {
			m.dlErr = msg.Err.Error()
			m.dlDone = true
			m.status = m.dlErr
		}
		if msg.Percent >= 0 {
			m.dlPct = msg.Percent / 100
		}
		if strings.HasPrefix(msg.Line, "media ") {
			m.dlURL = strings.TrimPrefix(msg.Line, "media ")
		}
		if msg.Line != "" {
			if n := len(m.dlLog); n == 0 || m.dlLog[n-1] != msg.Line {
				m.dlLog = append(m.dlLog, msg.Line)
			}
			if len(m.dlLog) > 40 {
				m.dlLog = m.dlLog[len(m.dlLog)-40:]
			}
			m.vp.SetContent(strings.Join(m.dlLog, "\n"))
			m.vp.GotoBottom()
		}
		if msg.Done {
			m.dlDone = true
			if m.dlErr == "" {
				m.status = "download finished"
			}
			return m, m.prog.SetPercent(1)
		}
		cmds := []tea.Cmd{listenDL(m.dlCh)}
		if msg.Percent >= 0 {
			cmds = append(cmds, m.prog.SetPercent(m.dlPct))
		}
		return m, tea.Batch(cmds...)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.screen == screenSetup || m.screen == screenEdit || (m.screen == screenList && m.input.Focused()) {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	if m.screen == screenDownload {
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.screen == screenSetup {
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "enter":
			key := strings.TrimSpace(m.input.Value())
			if key == "" {
				m.err = "key is empty"
				return m, nil
			}
			m.loading = true
			return m, m.saveKey(key)
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	if m.screen == screenEdit {
		switch msg.String() {
		case "esc":
			m.screen = m.editBack
			m.input.Blur()
			return m, nil
		case "enter":
			title := strings.TrimSpace(m.input.Value())
			if title == "" {
				return m, nil
			}
			if m.editKind == editUpload {
				return m.submitUpload(title)
			}
			m.loading = true
			switch m.editKind {
			case editCreateFolder:
				return m, m.createFolder(title)
			case editRenameFolder:
				return m, m.renameFolder(m.editCode, title)
			default:
				if m.editCode == "" {
					m.loading = false
					return m, nil
				}
				return m, m.editFile(m.editCode, title)
			}
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	if m.screen == screenConfirm {
		switch msg.String() {
		case "y", "Y", "enter":
			if m.confirmOp == confirmOpDotify {
				m.loading = true
				return m, m.dotifyFolderHere()
			}
			if m.confirmID == "" {
				m.screen = m.confirmBack
				return m, nil
			}
			m.loading = true
			if m.confirmFile {
				return m, m.deleteFile(m.confirmID)
			}
			return m, m.deleteFolder(m.confirmID)
		case "n", "N", "esc":
			m.screen = m.confirmBack
			if m.screen == 0 {
				m.screen = screenList
			}
			return m, nil
		}
		return m, nil
	}

	if m.screen == screenFormats {
		items := m.formatItems()
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc", "q":
			if m.detail != nil && m.detail.FileCode == m.dlCode {
				m.screen = screenDetail
			} else {
				m.screen = screenList
			}
			return m, nil
		case "up", "k":
			if m.dlFmtCursor > 0 {
				m.dlFmtCursor--
			}
		case "down", "j":
			if m.dlFmtCursor < len(items)-1 {
				m.dlFmtCursor++
			}
		case "enter":
			if m.dlFmtStep == 0 {
				if len(m.dlVideos) == 0 {
					return m, nil
				}
				picked := m.dlVideos[m.dlFmtCursor]
				m.dlPickedVideo = picked.ID
				if len(m.dlAudios) == 0 || !picked.VideoOnly() {
					return m.enqueueDownload(download.FormatSpec(m.dlPickedVideo, ""))
				}
				m.dlFmtStep = 1
				m.dlFmtCursor = download.DefaultAudioIndex(m.dlAudios)
				return m, nil
			}
			if m.dlFmtCursor >= len(m.dlAudios) {
				m.dlPickedAudio = ""
			} else {
				m.dlPickedAudio = m.dlAudios[m.dlFmtCursor].ID
			}
			return m.enqueueDownload(download.FormatSpec(m.dlPickedVideo, m.dlPickedAudio))
		}
		return m, nil
	}

	if m.screen == screenQueue {
		jobs := m.queue.Snapshot()
		if m.qcursor >= len(jobs) {
			m.qcursor = max(0, len(jobs)-1)
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc", "q", "backspace":
			m.screen = screenList
			return m, nil
		case "up", "k":
			if m.qcursor > 0 {
				m.qcursor--
			}
			return m, nil
		case "down", "j":
			if m.qcursor < len(jobs)-1 {
				m.qcursor++
			}
			return m, nil
		case "x":
			if len(jobs) == 0 {
				return m, nil
			}
			m.queue.Cancel(jobs[m.qcursor].ID)
			m.status = "cancelled"
			return m, nil
		}
		return m, nil
	}

	if m.screen == screenDetail {
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			return m, tea.Quit
		case "esc", "backspace":
			m.screen = screenList
			m.detail = nil
			return m, nil
		case "r":
			if m.detail != nil {
				m.loading = true
				return m, m.loadDetail(m.detail.FileCode)
			}
		case "d":
			if m.detail != nil {
				return m.prepareFormats(m.detail.FileCode)
			}
		case "e":
			if m.detail != nil {
				return m.beginEdit(editRenameFile, m.detail.FileCode, m.detail.FileTitle, screenDetail)
			}
		case "E":
			if m.detail != nil {
				m.loading = true
				return m, m.dotifyOneFile(m.detail.FileCode)
			}
		case "y":
			if m.detail != nil {
				return m.yank("page", m.detail.PageURL())
			}
		case "Y":
			if m.detail != nil {
				return m.yank("code", m.detail.FileCode)
			}
		case "ctrl+y":
			if m.detail != nil {
				m.status = "copying HLS…"
				return m, m.yankHLS(m.detail.FileCode)
			}
		case "D":
			m.screen = screenQueue
			return m, nil
		case "m":
			if m.detail != nil {
				m.moveCode = m.detail.FileCode
				m.moveTitle = m.detail.FileTitle
				m.screen = screenList
				m.status = "move: open a folder, then press m to drop"
				return m, nil
			}
		case "x", "delete":
			if m.detail != nil {
				return m.askDelete(true, m.detail.FileCode, m.detail.FileTitle, screenDetail)
			}
		}
		return m, nil
	}

	// list
	if m.input.Focused() && m.screen == screenList {
		switch msg.String() {
		case "esc":
			m.input.Blur()
			m.input.SetValue("")
			m.searching = false
			m.search = ""
			m.loading = true
			return m, m.loadList()
		case "enter":
			m.search = strings.TrimSpace(m.input.Value())
			m.searching = m.search != ""
			m.page = 1
			m.input.Blur()
			m.loading = true
			return m, m.loadList()
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		if m.moveCode != "" {
			m.moveCode = ""
			m.moveTitle = ""
			m.status = "move cancelled"
			return m, nil
		}
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
		}
	case "pgup":
		m.cursor = max(0, m.cursor-10)
	case "pgdown":
		m.cursor = min(len(m.rows)-1, m.cursor+10)
	case "r":
		m.loading = true
		return m, m.loadList()
	case "s":
		m.sort = m.sort.Next()
		m.rows = sortRows(m.rows, m.sort)
		m.status = "sort " + m.sort.Label()
		return m, nil
	case "c":
		return m.beginEdit(editCreateFolder, "", "", screenList)
	case "u":
		return m.beginEdit(editUpload, "", "", screenList)
	case "D":
		m.screen = screenQueue
		return m, nil
	case "/":
		m.input.EchoMode = textinput.EchoNormal
		m.input.Placeholder = "search title"
		m.input.SetValue(m.search)
		m.input.Focus()
		return m, textinput.Blink
	case "n":
		if m.searching && m.page < m.pages {
			m.page++
			m.loading = true
			return m, m.loadList()
		}
	case "p":
		if m.searching && m.page > 1 {
			m.page--
			m.loading = true
			return m, m.loadList()
		}
	case "backspace", "esc":
		if m.moveCode != "" {
			m.moveCode = ""
			m.moveTitle = ""
			m.status = "move cancelled"
			return m, nil
		}
		if m.searching {
			m.searching = false
			m.search = ""
			m.page = 1
			m.loading = true
			return m, m.loadList()
		}
		if len(m.stack) > 1 {
			m.stack = m.stack[:len(m.stack)-1]
			m.cursor = 0
			m.loading = true
			return m, m.loadList()
		}
	case "enter":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind == rowFolder {
			m.stack = append(m.stack, parent{id: r.id, name: r.title})
			m.cursor = 0
			m.loading = true
			return m, m.loadList()
		}
		m.loading = true
		return m, m.loadDetail(r.code)
	case "d":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind != rowFile {
			return m, nil
		}
		return m.prepareFormats(r.code)
	case "e":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind == rowFolder {
			return m.beginEdit(editRenameFolder, r.id, r.title, screenList)
		}
		return m.beginEdit(editRenameFile, r.code, r.title, screenList)
	case "E":
		return m.askDotify(screenList)
	case "x", "delete":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind == rowFolder {
			return m.askDelete(false, r.id, r.title, screenList)
		}
		return m.askDelete(true, r.code, r.title, screenList)
	case "m":
		if m.moveCode != "" {
			m.loading = true
			return m, m.moveFileTo(m.moveCode, m.currentFolder())
		}
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind != rowFile {
			return m, nil
		}
		m.moveCode = r.code
		m.moveTitle = r.title
		m.status = "move: navigate, then m to drop here"
		return m, nil
	case "y":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind != rowFile {
			return m, nil
		}
		return m.yank("page", "https://uqload.vc/"+r.code+".html")
	case "Y":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind != rowFile {
			return m, nil
		}
		return m.yank("code", r.code)
	case "ctrl+y":
		if len(m.rows) == 0 {
			return m, nil
		}
		r := m.rows[m.cursor]
		if r.kind != rowFile {
			return m, nil
		}
		m.status = "copying HLS…"
		return m, m.yankHLS(r.code)
	}
	return m, nil
}

func (m model) yank(what, text string) (model, tea.Cmd) {
	if err := clip.Copy(text); err != nil {
		m.err = err.Error()
		return m, nil
	}
	m.status = "copied " + what
	m.err = ""
	return m, nil
}

func (m model) askDelete(file bool, id, name string, back screen) (model, tea.Cmd) {
	m.confirmOp = confirmOpDelete
	m.confirmFile = file
	m.confirmID = id
	m.confirmName = name
	m.confirmBack = back
	m.screen = screenConfirm
	m.err = ""
	return m, nil
}

func (m model) askDotify(back screen) (model, tea.Cmd) {
	m.confirmOp = confirmOpDotify
	m.confirmFile = false
	m.confirmID = ""
	m.confirmName = "all file titles in this folder (_ → .)"
	m.confirmBack = back
	m.screen = screenConfirm
	m.err = ""
	return m, nil
}

func (m model) beginEdit(kind editKind, code, current string, back screen) (model, tea.Cmd) {
	m.editKind = kind
	m.editCode = code
	m.editBack = back
	m.screen = screenEdit
	m.err = ""
	m.input.EchoMode = textinput.EchoNormal
	switch kind {
	case editCreateFolder:
		m.input.Placeholder = "new folder name"
		m.input.SetValue("")
	case editUpload:
		m.input.Placeholder = "path, glob, folder or https://…"
		m.input.SetValue("")
	case editRenameFolder:
		m.input.Placeholder = "folder name"
		m.input.SetValue(current)
	default:
		m.input.Placeholder = "new file name"
		m.input.SetValue(current)
	}
	m.input.CursorEnd()
	m.input.Focus()
	return m, textinput.Blink
}

func apiClient(cfg *config.Config) *api.Client {
	return api.New(cfg.BaseURL, cfg.APIKey)
}

func (m model) formatItems() []string {
	if m.dlFmtStep == 0 {
		out := make([]string, len(m.dlVideos))
		for i, f := range m.dlVideos {
			out[i] = f.Label()
		}
		return out
	}
	out := make([]string, 0, len(m.dlAudios)+1)
	for _, f := range m.dlAudios {
		out = append(out, f.Label())
	}
	out = append(out, "(video only, no audio)")
	return out
}
