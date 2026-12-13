package download

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var fileCodeRe = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

// FileRef is a uqload file code, player page URL, or direct HLS URL.
type FileRef struct {
	Code     string
	PageURL  string
	MediaURL string
}

func (r FileRef) Referer() string {
	if r.PageURL != "" {
		return r.PageURL
	}
	if r.Code != "" {
		return PageURL(r.Code)
	}
	return "https://uqload.vc/"
}

// ParseFileRef accepts a file code, https://uqload.vc/CODE.html, or a direct .m3u8 URL.
func ParseFileRef(input string) (FileRef, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return FileRef{}, fmt.Errorf("empty input")
	}
	lower := strings.ToLower(input)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		if strings.Contains(lower, ".m3u8") {
			return FileRef{MediaURL: input, PageURL: "https://uqload.vc/"}, nil
		}
		u, err := url.Parse(input)
		if err != nil {
			return FileRef{}, err
		}
		host := strings.ToLower(u.Hostname())
		if host == "uqload.vc" || strings.HasSuffix(host, ".uqload.vc") {
			base := strings.TrimSuffix(strings.TrimPrefix(u.EscapedPath(), "/"), ".html")
			if i := strings.LastIndexByte(base, '/'); i >= 0 {
				base = base[i+1:]
			}
			if fileCodeRe.MatchString(base) {
				return FileRef{Code: base, PageURL: PageURL(base)}, nil
			}
		}
		return FileRef{}, fmt.Errorf("not a uqload player page or HLS URL: %s", input)
	}
	if fileCodeRe.MatchString(input) {
		return FileRef{Code: input, PageURL: PageURL(input)}, nil
	}
	return FileRef{}, fmt.Errorf("invalid file code or URL: %s", input)
}