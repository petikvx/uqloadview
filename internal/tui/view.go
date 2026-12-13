package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"uqloadview/internal/api"
	"uqloadview/internal/queue"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	bannerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("249"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	selStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Background(lipgloss.Color("57")).Bold(true)
	folderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("117"))
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	dim         = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
)

func (m model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("UQLoad View"))
	b.WriteString("\n")
	b.WriteString(m.banner())
	b.WriteString("\n")
	if m.loading {
		b.WriteString(m.spin.View() + " loading…\n")
	}
	if m.err != "" {
		b.WriteString(errStyle.Render(m.err) + "\n")
	}

	switch m.screen {
	case screenSetup:
		b.WriteString("\n  " + m.status + "\n\n  " + m.input.View() + "\n\n")
		b.WriteString(helpStyle.Render("  enter save  ·  esc quit"))
	case screenList:
		b.WriteString(m.viewList())
	case screenDetail:
		b.WriteString(m.viewDetail())
	case screenEdit:
		label := "Rename file"
		switch m.editKind {
		case editCreateFolder:
			label = "New folder"
		case editRenameFolder:
			label = "Rename folder"
		case editUpload:
			label = "Upload"
		}
		b.WriteString(fmt.Sprintf("\n  %s %s\n  %s\n", label, dim.Render(m.editCode), m.input.View()))
		hint := "  enter save  ·  esc cancel"
		if m.editKind == editUpload {
			hint = "  enter queue  ·  glob / folder / https://  ·  esc cancel"
		}
		b.WriteString(helpStyle.Render(hint))
	case screenConfirm:
		if m.confirmOp == confirmOpDotify {
			b.WriteString(okStyle.Render(fmt.Sprintf("\n  Replace _ with . in %s ?  y/n", m.confirmName)))
		} else {
			kind := "file"
			hint := ""
			if !m.confirmFile {
				kind = "folder"
				hint = "\n  (folder must be empty)"
			}
			b.WriteString(errStyle.Render(fmt.Sprintf("\n  Delete %s %q ?  y/n", kind, m.confirmName)))
			b.WriteString(dim.Render(hint))
		}
	case screenFormats:
		b.WriteString(m.viewFormats())
	case screenQueue:
		b.WriteString(m.viewQueue())
	case screenDownload:
		b.WriteString(m.viewDownload())
	}
	if sum := m.queueSummary(); sum != "" && m.screen != screenQueue {
		b.WriteString("\n" + okStyle.Render("  "+sum) + dim.Render("  ·  D queue"))
	}
	return b.String()
}

func (m model) banner() string {
	if m.account == nil {
		path := strings.Join(folderPath(m.stack), " / ")
		return bannerStyle.Render("  " + path)
	}
	a := m.account
	prem := "free"
	if a.Premium.Int() != 0 {
		prem = "premium until " + a.PremiumExpire
	}
	line := fmt.Sprintf("  %s  ·  %s  ·  %s files  ·  %s used / %s left  ·  bal %s",
		a.Login, prem, a.FilesTotal,
		api.FormatBytes(a.StorageUsed.Int64()),
		api.FormatBytes(a.StorageLeft.Int64()),
		a.Balance)
	path := "  " + strings.Join(folderPath(m.stack), " / ") + "  ·  " + m.sort.Label()
	if m.searching {
		path = fmt.Sprintf("  search %q  ·  page %d/%d  ·  %s", m.search, m.page, max(m.pages, 1), m.sort.Label())
	}
	if m.moveCode != "" {
		path += "  ·  MOVE " + trunc(m.moveTitle, 24)
	}
	return bannerStyle.Render(line) + "\n" + dim.Render(path)
}

func (m model) viewList() string {
	var b strings.Builder
	if m.input.Focused() && m.screen == screenList {
		b.WriteString("\n  search: " + m.input.View() + "\n")
	}
	if len(m.rows) == 0 && !m.loading {
		b.WriteString(dim.Render("\n  (empty folder)\n"))
	}
	start := 0
	visible := max(5, m.height-10)
	if m.cursor >= start+visible {
		start = m.cursor - visible + 1
	}
	if m.cursor < start {
		start = m.cursor
	}
	end := min(len(m.rows), start+visible)
	for i := start; i < end; i++ {
		r := m.rows[i]
		line := m.formatRow(r)
		if i == m.cursor {
			line = selStyle.Render("▸ " + line)
		} else if r.kind == rowFolder {
			line = folderStyle.Render("  " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  enter open  ·  e rename  ·  E _→.  ·  c folder  ·  u upload  ·  x delete  ·  m move  ·  d download  ·  s sort  ·  y copy  ·  D queue  ·  q quit"))
	if m.status != "" {
		b.WriteString("\n  " + okStyle.Render(m.status))
	}
	return b.String()
}

func (m model) formatRow(r row) string {
	titleW := max(18, m.width-52)
	if r.kind == rowFolder {
		return fmt.Sprintf("[DIR] %s  id %s", padTrunc(r.title, titleW), r.id)
	}
	mark := "    "
	if m.idx != nil && m.idx.IsComplete(r.code) {
		mark = "[DL]"
	} else if m.jobStatus(r.code) == queue.StatusRunning {
		mark = "[>>]"
	} else if m.jobStatus(r.code) == queue.StatusQueued {
		mark = "[..]"
	}
	return fmt.Sprintf("%s %s  %s  %8s  %s",
		mark, padTrunc(r.title, titleW), r.code, api.FormatDuration(r.length), r.uploaded)
}

func (m model) viewDetail() string {
	if m.detail == nil {
		return dim.Render("\n  no file")
	}
	f := m.detail
	var b strings.Builder
	b.WriteString("\n")
	kv := func(k, v string) {
		b.WriteString(fmt.Sprintf("  %-12s %s\n", k, v))
	}
	kv("title", f.FileTitle)
	kv("code", f.FileCode)
	kv("created", f.FileCreated)
	kv("length", api.FormatDuration(f.FileLength.String()))
	kv("views", fmt.Sprintf("%s (full %s)", f.FileViews, f.FileViewsFull))
	kv("public", f.FilePublic.String())
	kv("adult", f.FileAdult.String())
	kv("folder", f.FileFldID.String())
	kv("tags", f.Tags)
	kv("can play", fmt.Sprintf("%d", f.CanPlay.Int()))
	kv("last dl", f.FileLastDownload)
	kv("page", f.PageURL())
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  d download  ·  e rename  ·  E _→.  ·  m move  ·  y/Y copy  ·  x delete  ·  esc back"))
	return b.String()
}

func (m model) viewFormats() string {
	var b strings.Builder
	b.WriteString("\n  " + dim.Render(trunc(m.dlURL, max(20, m.width-6))) + "\n")
	if m.dlFmtStep == 0 {
		b.WriteString(okStyle.Render("\n  Video format") + dim.Render("  → then audio") + "\n\n")
	} else {
		b.WriteString(dim.Render("\n  video: "+m.dlPickedVideo) + "\n")
		b.WriteString(okStyle.Render("  Audio format") + "\n\n")
	}
	items := m.formatItems()
	for i, line := range items {
		if i == m.dlFmtCursor {
			b.WriteString(selStyle.Render("▸ "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  j/k move  ·  enter select  ·  esc back"))
	return b.String()
}

func (m model) viewQueue() string {
	var b strings.Builder
	b.WriteString("\n  Transfer queue  " + dim.Render("(1 DL + 1 UL in parallel)") + "\n\n")
	jobs := m.queue.Snapshot()
	if len(jobs) == 0 {
		b.WriteString(dim.Render("  (empty)\n"))
	}
	cur := m.qcursor
	if cur >= len(jobs) {
		cur = max(0, len(jobs)-1)
	}
	for i, j := range jobs {
		kind := "DL"
		switch j.Kind {
		case queue.KindUpload:
			kind = "UL"
		case queue.KindURL:
			kind = "URL"
		}
		line := fmt.Sprintf("%s %-8s %5.0f%%  %s  %s", kind, j.Status, j.Percent, padTrunc(j.Title, 28), j.Code)
		if j.Speed != "" {
			line += "  " + j.Speed
		}
		if j.ETA != "" {
			line += "  ETA " + j.ETA
		}
		if j.Line != "" && j.Status == queue.StatusRunning {
			line += "  " + j.Line
		}
		if j.Err != "" {
			line += "  " + j.Err
		}
		switch {
		case i == cur:
			b.WriteString(selStyle.Render("▸ "+line) + "\n")
		case j.Status == queue.StatusError:
			b.WriteString(errStyle.Render("  "+line) + "\n")
		case j.Status == queue.StatusRunning:
			b.WriteString(okStyle.Render("  "+line) + "\n")
		default:
			b.WriteString("  " + line + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  j/k move  ·  x cancel selected  ·  esc back"))
	if m.status != "" {
		b.WriteString("\n  " + okStyle.Render(m.status))
	}
	return b.String()
}

func (m model) queueSummary() string {
	if m.queue == nil {
		return ""
	}
	return m.queue.Summary()
}

func (m model) jobStatus(code string) queue.Status {
	if m.queue == nil {
		return ""
	}
	for _, j := range m.queue.Snapshot() {
		if j.Code == code {
			return j.Status
		}
	}
	return ""
}

func (m model) viewDownload() string {
	var b strings.Builder
	b.WriteString("\n  " + dim.Render(m.dlURL) + "\n")
	b.WriteString("  " + dim.Render("→ "+m.cfg.DownloadDir) + "\n\n")
	b.WriteString("  " + m.prog.View() + "\n\n")
	b.WriteString(m.vp.View())
	b.WriteString("\n")
	if m.dlDone {
		if m.dlErr != "" {
			b.WriteString(errStyle.Render("  " + m.dlErr))
		} else {
			b.WriteString(okStyle.Render("  done"))
		}
		b.WriteString("\n" + helpStyle.Render("  esc back"))
	} else {
		b.WriteString(helpStyle.Render("  esc cancel  ·  q quit"))
	}
	return b.String()
}

func folderPath(stack []parent) []string {
	out := make([]string, len(stack))
	for i, p := range stack {
		out[i] = p.name
	}
	return out
}

func trunc(s string, n int) string {
	if n <= 1 {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func padTrunc(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return trunc(s, n)
	}
	return s + strings.Repeat(" ", n-len(r))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
