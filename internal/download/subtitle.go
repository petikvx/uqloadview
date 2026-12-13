package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SubtitleBasename is the sidecar name VLC expects beside Title.mp4 (Title_fre.vtt).
func SubtitleBasename(title string) string {
	video := OutputBasename(title)
	if video == "" {
		return ""
	}
	return strings.TrimSuffix(video, ".mp4") + "_fre.vtt"
}

// SubtitlePath joins the download directory with SubtitleBasename.
func SubtitlePath(dir, title string) string {
	base := SubtitleBasename(title)
	if base == "" {
		return ""
	}
	return filepath.Join(dir, base)
}

// SaveSubtitle downloads a .vtt next to the video file.
func SaveSubtitle(ctx context.Context, vttURL, referer, dest string) error {
	vttURL = strings.TrimSpace(vttURL)
	dest = strings.TrimSpace(dest)
	if vttURL == "" {
		return fmt.Errorf("subtitle url is empty")
	}
	if dest == "" {
		return fmt.Errorf("subtitle destination is empty")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, vttURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("subtitle http %d", resp.StatusCode)
	}

	tmp := dest + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, io.LimitReader(resp.Body, 32<<20))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dest)
}