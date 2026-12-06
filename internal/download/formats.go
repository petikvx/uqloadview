package download

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type Format struct {
	ID             string
	Ext            string
	Resolution     string
	Width          int
	Height         int
	FPS            float64
	VCodec         string
	ACodec         string
	Language       string
	Note           string
	TBR            float64
	FilesizeApprox int64
}

func (f Format) HasVideo() bool {
	return f.VCodec != "" && f.VCodec != "none"
}

func (f Format) HasAudio() bool {
	return f.ACodec != "" && f.ACodec != "none"
}

func (f Format) AudioOnly() bool {
	return f.HasAudio() && !f.HasVideo()
}

func (f Format) VideoOnly() bool {
	return f.HasVideo() && !f.HasAudio()
}

func (f Format) Label() string {
	var parts []string
	parts = append(parts, f.ID)
	if f.Resolution != "" && f.Resolution != "audio only" {
		parts = append(parts, f.Resolution)
	}
	if f.FPS > 0 && f.HasVideo() {
		parts = append(parts, fmt.Sprintf("%.0ffps", f.FPS))
	}
	if f.HasVideo() {
		parts = append(parts, f.VCodec)
	}
	if f.AudioOnly() {
		lang := f.Language
		if lang == "" {
			lang = f.Note
		}
		if lang != "" {
			parts = append(parts, lang)
		} else {
			parts = append(parts, "audio")
		}
		if f.Note != "" && f.Note != lang {
			parts = append(parts, f.Note)
		}
	}
	if f.TBR > 0 {
		parts = append(parts, fmt.Sprintf("%.0fk", f.TBR))
	}
	if f.FilesizeApprox > 0 {
		parts = append(parts, approxSize(f.FilesizeApprox))
	}
	return strings.Join(parts, "  ·  ")
}

func FormatSpec(videoID, audioID string) string {
	videoID = strings.TrimSpace(videoID)
	audioID = strings.TrimSpace(audioID)
	switch {
	case videoID != "" && audioID != "":
		return videoID + "+" + audioID
	case videoID != "":
		return videoID
	case audioID != "":
		return audioID
	default:
		return "bv*+ba/b"
	}
}

func ListFormats(ctx context.Context, bin, mediaURL, referer string) ([]Format, error) {
	if bin == "" {
		bin = "yt-dlp"
	}
	if _, err := exec.LookPath(bin); err != nil && filepath.Base(bin) == bin {
		return nil, fmt.Errorf("yt-dlp not found in PATH (%s)", bin)
	}
	args := []string{"-J", "--no-download", "--no-playlist", "--no-warnings", "--skip-download"}
	if referer != "" {
		args = append(args, "--referer", referer)
	}
	args = append(args, mediaURL)
	cmd := exec.CommandContext(ctx, bin, args...)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("yt-dlp -J: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, fmt.Errorf("yt-dlp -J: %w", err)
	}
	return parseFormatsJSON(out)
}

func parseFormatsJSON(raw []byte) ([]Format, error) {
	var dump struct {
		Formats []struct {
			FormatID       string  `json:"format_id"`
			Ext            string  `json:"ext"`
			Resolution     string  `json:"resolution"`
			Width          int     `json:"width"`
			Height         int     `json:"height"`
			FPS            float64 `json:"fps"`
			VCodec         string  `json:"vcodec"`
			ACodec         string  `json:"acodec"`
			Language       string  `json:"language"`
			FormatNote     string  `json:"format_note"`
			TBR            float64 `json:"tbr"`
			FilesizeApprox int64   `json:"filesize_approx"`
			Protocol       string  `json:"protocol"`
		} `json:"formats"`
	}
	if err := json.Unmarshal(raw, &dump); err != nil {
		return nil, fmt.Errorf("parse yt-dlp json: %w", err)
	}
	var out []Format
	for _, f := range dump.Formats {
		if f.FormatID == "" {
			continue
		}
		vc := f.VCodec
		ac := f.ACodec
		if vc == "" {
			vc = "none"
		}
		if ac == "" {
			ac = "none"
		}
		if vc == "none" && ac == "none" {
			continue
		}
		out = append(out, Format{
			ID:             f.FormatID,
			Ext:            f.Ext,
			Resolution:     f.Resolution,
			Width:          f.Width,
			Height:         f.Height,
			FPS:            f.FPS,
			VCodec:         vc,
			ACodec:         ac,
			Language:       f.Language,
			Note:           f.FormatNote,
			TBR:            f.TBR,
			FilesizeApprox: f.FilesizeApprox,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no formats reported by yt-dlp")
	}
	return out, nil
}

func SplitFormats(all []Format) (video, audio []Format) {
	for _, f := range all {
		switch {
		case f.AudioOnly():
			audio = append(audio, f)
		case f.HasVideo():
			video = append(video, f)
		}
	}
	return video, audio
}

func DefaultVideoIndex(video []Format) int {
	if len(video) == 0 {
		return 0
	}
	best := 0
	for i, f := range video {
		cur := video[best]
		if f.Height > cur.Height || (f.Height == cur.Height && f.TBR > cur.TBR) {
			best = i
		}
	}
	return best
}

func DefaultAudioIndex(audio []Format) int {
	if len(audio) == 0 {
		return 0
	}
	for i, f := range audio {
		lang := strings.ToLower(f.Language + " " + f.Note + " " + f.ID)
		if strings.Contains(lang, "fr") || strings.Contains(lang, "fran") {
			return i
		}
	}
	if len(audio) > 0 {
		return 0
	}
	return 0
}

func approxSize(n int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("~%.2fGiB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("~%.0fMiB", float64(n)/float64(mb))
	default:
		return fmt.Sprintf("~%dKiB", n/kb)
	}
}
