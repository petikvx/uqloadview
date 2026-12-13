package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	packerRe = regexp.MustCompile(`(?s)eval\(function\(p,a,c,k,e,d\).*?return p\}\('(.*)',(\d+),(\d+),'(.*)'\.split\('\|'\)\)`)
	m3u8Re   = regexp.MustCompile(`https?://[^\s"'<>\\]+?\.m3u8[^\s"'<>\\]*`)
	vttRe    = regexp.MustCompile(`https?://[^\s"'<>\\]+?\.vtt[^\s"'<>\\]*`)
)

func PageURL(code string) string {
	return "https://uqload.vc/" + code + ".html"
}

// VTTFromPage finds a WebVTT track on the player page (e.g. CODE_fre.vtt).
func VTTFromPage(ctx context.Context, code, lang string) (string, error) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		lang = "fre"
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return "", fmt.Errorf("file code required for subtitles")
	}
	page := PageURL(code)
	body, err := fetchPage(ctx, page)
	if err != nil {
		return "", err
	}
	if u := pickVTT(body+"\n"+unpackAll(body), code, lang); u != "" {
		return u, nil
	}
	return "", nil
}

func pickVTT(blob, code, lang string) string {
	urls := unique(vttRe.FindAllString(blob, -1))
	exact := strings.ToLower(code + "_" + lang + ".vtt")
	for _, u := range urls {
		u = strings.ReplaceAll(u, `\/`, "/")
		if strings.Contains(strings.ToLower(u), exact) {
			return u
		}
	}
	suffix := strings.ToLower("_" + lang + ".vtt")
	for _, u := range urls {
		u = strings.ReplaceAll(u, `\/`, "/")
		if strings.Contains(strings.ToLower(u), suffix) {
			return u
		}
	}
	return ""
}

func HLSFromPage(ctx context.Context, code, quality string) (string, error) {
	page := PageURL(code)
	body, err := fetchPage(ctx, page)
	if err != nil {
		return "", err
	}
	decoded := unpackAll(body)
	blob := body + "\n" + decoded
	urls := unique(m3u8Re.FindAllString(blob, -1))
	var usable []string
	for _, u := range urls {
		u = strings.ReplaceAll(u, `\/`, "/")
		if isPromo(u) {
			continue
		}
		usable = append(usable, u)
	}
	if len(usable) == 0 {
		return "", fmt.Errorf("no HLS master.m3u8 found on %s", page)
	}
	if picked := pickQuality(usable, code, quality); picked != "" {
		return picked, nil
	}
	return usable[0], nil
}

func fetchPage(ctx context.Context, page string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, page, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("player page http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unpackAll(src string) string {
	var out strings.Builder
	matches := packerRe.FindAllStringSubmatch(src, -1)
	for _, m := range matches {
		if len(m) != 5 {
			continue
		}
		payload := m[1]
		base, err1 := strconv.Atoi(m[2])
		count, err2 := strconv.Atoi(m[3])
		if err1 != nil || err2 != nil || base < 2 {
			continue
		}
		out.WriteString(unpack(payload, base, count, strings.Split(m[4], "|")))
		out.WriteByte('\n')
	}
	return out.String()
}

func unpack(p string, base, count int, dict []string) string {
	for i := count - 1; i >= 0; i-- {
		if i >= len(dict) || dict[i] == "" {
			continue
		}
		token := toBase(i, base)
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(token) + `\b`)
		p = re.ReplaceAllString(p, dict[i])
	}
	return p
}

func toBase(n, base int) string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = digits[n%base]
		n /= base
	}
	return string(buf[i:])
}

func pickQuality(urls []string, code, quality string) string {
	quality = strings.ToLower(strings.TrimSpace(quality))
	if quality != "" {
		needle := "_" + quality + "/"
		for _, u := range urls {
			if strings.Contains(u, code) && strings.Contains(u, needle) {
				return u
			}
		}
		for _, u := range urls {
			if strings.Contains(u, needle) {
				return u
			}
		}
	}
	for _, q := range []string{"_h/", "_o/", "_n/", "_l/"} {
		for _, u := range urls {
			if strings.Contains(u, code) && strings.Contains(u, q) {
				return u
			}
		}
	}
	for _, u := range urls {
		if strings.Contains(u, code) {
			return u
		}
	}
	return ""
}

func isPromo(u string) bool {
	u = strings.ToLower(u)
	return strings.Contains(u, "/promo/") || strings.Contains(u, "promo.mp4") || strings.Contains(u, "/taunt/")
}

func unique(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
