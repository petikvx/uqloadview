package download

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var (
	progressRe = regexp.MustCompile(`(?i)\[download\]\s+([0-9.]+)%`)
	speedRe    = regexp.MustCompile(`(?i)\bat\s+([0-9.]+(?:[KMG]i?B)/s)`)
	etaRe      = regexp.MustCompile(`(?i)\bETA\s+([0-9:]+)`)
)

type Progress struct {
	Percent float64
	Speed   string
	ETA     string
	Line    string
	Err     error
	Done    bool
}

type Options struct {
	YTDLPPath string
	OutputDir string
	Template  string
	Stdout    bool
	URL       string
	Referer   string
	Title     string
	FileCode  string
	Format    string
	Continue  bool
}

func Run(ctx context.Context, opt Options, onProgress func(Progress)) error {
	if opt.URL == "" {
		return fmt.Errorf("download url is empty")
	}
	bin := opt.YTDLPPath
	if bin == "" {
		bin = "yt-dlp"
	}
	if _, err := exec.LookPath(bin); err != nil && filepath.Base(bin) == bin {
		return fmt.Errorf("yt-dlp not found in PATH (%s): install it or set ytdlp_path", bin)
	}

	args := []string{"--newline", "--no-playlist", "--progress", "--no-warnings"}
	if opt.Continue {
		args = append(args, "--continue")
	}
	if opt.Referer != "" {
		args = append(args, "--referer", opt.Referer, "--add-header", "Referer:"+opt.Referer)
	}
	format := strings.TrimSpace(opt.Format)
	if format == "" && strings.Contains(strings.ToLower(opt.URL), ".m3u8") {
		format = "bv*+ba/b"
	}
	if format != "" {
		args = append(args, "-f", format)
	}
	if strings.Contains(strings.ToLower(opt.URL), ".m3u8") || strings.Contains(format, "+") {
		args = append(args, "--merge-output-format", "mp4", "--concurrent-fragments", "8")
	}
	if opt.Stdout {
		args = append(args, "-o", "-")
	} else {
		if err := os.MkdirAll(opt.OutputDir, 0o755); err != nil {
			return err
		}
		tpl := opt.Template
		if tpl == "" {
			name := "%(title)s [%(id)s].%(ext)s"
			if opt.Title != "" {
				safe := sanitizeName(opt.Title)
				id := opt.FileCode
				if id == "" {
					id = "%(id)s"
				}
				name = safe + " [" + id + "].%(ext)s"
			}
			tpl = filepath.Join(opt.OutputDir, name)
		}
		args = append(args, "-o", tpl)
	}
	args = append(args, opt.URL)

	cmd := exec.CommandContext(ctx, bin, args...)
	if opt.Stdout {
		cmd.Stdout = os.Stdout
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	var stdout io.ReadCloser
	if !opt.Stdout {
		stdout, err = cmd.StdoutPipe()
		if err != nil {
			return err
		}
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	var wg sync.WaitGroup
	scan := func(r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			line := sc.Text()
			p := Progress{Line: line, Percent: parsePercent(line), Speed: parseSpeed(line), ETA: parseETA(line)}
			if onProgress != nil {
				onProgress(p)
			}
		}
	}
	wg.Add(1)
	go scan(stderr)
	if stdout != nil {
		wg.Add(1)
		go scan(stdout)
	}
	waitErr := cmd.Wait()
	wg.Wait()
	if waitErr != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("yt-dlp: %w", waitErr)
	}
	if onProgress != nil {
		onProgress(Progress{Percent: 100, Done: true, Line: "done"})
	}
	return nil
}

func sanitizeName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		default:
			return r
		}
	}, s)
	if s == "" {
		return "video"
	}
	return s
}

func parseSpeed(line string) string {
	m := speedRe.FindStringSubmatch(line)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func parseETA(line string) string {
	m := etaRe.FindStringSubmatch(line)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func parsePercent(line string) float64 {
	m := progressRe.FindStringSubmatch(line)
	if len(m) < 2 {
		return -1
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return -1
	}
	return v
}
