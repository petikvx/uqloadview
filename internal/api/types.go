package api

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Envelope struct {
	Msg        string          `json:"msg"`
	ServerTime string          `json:"server_time"`
	Status     FlexInt         `json:"status"`
	Result     json.RawMessage `json:"result"`
}

type APIError struct {
	Status int
	Msg    string
}

func (e *APIError) Error() string {
	if e.Msg == "" {
		return fmt.Sprintf("uqload api: status %d", e.Status)
	}
	return fmt.Sprintf("uqload api: %s (status %d)", e.Msg, e.Status)
}

type AccountInfo struct {
	FilesTotal    FlexString `json:"files_total"`
	StorageLeft   FlexInt64  `json:"storage_left"`
	Login         string     `json:"login"`
	Email         string     `json:"email"`
	PremiumExpire string     `json:"premium_expire"`
	Balance       FlexString `json:"balance"`
	Premium       FlexInt    `json:"premium"`
	StorageUsed   FlexInt64  `json:"storage_used"`
}

type AccountStat struct {
	Downloads    FlexString `json:"downloads"`
	ProfitViews  FlexString `json:"profit_views"`
	ViewsAdb     FlexString `json:"views_adb"`
	Sales        FlexString `json:"sales"`
	ProfitSales  FlexString `json:"profit_sales"`
	ProfitRefs   FlexString `json:"profit_refs"`
	ProfitSite   FlexString `json:"profit_site"`
	Views        FlexString `json:"views"`
	Refs         FlexString `json:"refs"`
	Day          string     `json:"day"`
	ProfitTotal  FlexString `json:"profit_total"`
	ViewsPremium FlexString `json:"views_prem"`
}

type FileListResult struct {
	Files        []FileListItem `json:"files"`
	ResultsTotal FlexInt        `json:"results_total"`
	Pages        FlexInt        `json:"pages"`
	Results      FlexInt        `json:"results"`
}

type FileListItem struct {
	Thumbnail string     `json:"thumbnail"`
	Link      string     `json:"link"`
	FileCode  string     `json:"file_code"`
	CanPlay   FlexInt    `json:"canplay"`
	Length    FlexString `json:"length"`
	Views     FlexString `json:"views"`
	Uploaded  string     `json:"uploaded"`
	Public    FlexString `json:"public"`
	FldID     FlexString `json:"fld_id"`
	Title     string     `json:"title"`
}

func (f FileListItem) PageURL() string {
	if f.Link != "" {
		return f.Link
	}
	if f.FileCode == "" {
		return ""
	}
	return "https://uqload.vc/" + f.FileCode + ".html"
}

type FileInfo struct {
	FileViewsFull    FlexString `json:"file_views_full"`
	CatID            FlexString `json:"cat_id"`
	PlayerImg        string     `json:"player_img"`
	Status           FlexInt    `json:"status"`
	FileCode         string     `json:"file_code"`
	FileLastDownload string     `json:"file_last_download"`
	CanPlay          FlexInt    `json:"canplay"`
	FilePublic       FlexString `json:"file_public"`
	FileLength       FlexString `json:"file_length"`
	FileTitle        string     `json:"file_title"`
	FileViews        FlexString `json:"file_views"`
	FileCreated      string     `json:"file_created"`
	FilePremiumOnly  FlexString `json:"file_premium_only"`
	FileAdult        FlexString `json:"file_adult"`
	FileFldID        FlexString `json:"file_fld_id"`
	Tags             string     `json:"tags"`
}

func (f FileInfo) PageURL() string {
	if f.FileCode == "" {
		return ""
	}
	return "https://uqload.vc/" + f.FileCode + ".html"
}

type DirectLink struct {
	Versions   []DirectVersion `json:"versions"`
	FileLength FlexString      `json:"file_length"`
	PlayerImg  string          `json:"player_img"`
	HLSDirect  string          `json:"hls_direct"`
}

type DirectVersion struct {
	URL  string     `json:"url"`
	Name string     `json:"name"`
	Size FlexString `json:"size"`
}

func (d *DirectLink) Pick(quality string, preferHLS bool) string {
	if d == nil {
		return ""
	}
	if preferHLS && strings.TrimSpace(d.HLSDirect) != "" {
		return PreferHTTPS(d.HLSDirect)
	}
	if quality != "" {
		for _, v := range d.Versions {
			if strings.EqualFold(v.Name, quality) && v.URL != "" {
				return PreferHTTPS(v.URL)
			}
		}
	}
	for _, name := range []string{"o", "n", "h", "l"} {
		for _, v := range d.Versions {
			if strings.EqualFold(v.Name, name) && v.URL != "" {
				return PreferHTTPS(v.URL)
			}
		}
	}
	if len(d.Versions) > 0 && d.Versions[0].URL != "" {
		return PreferHTTPS(d.Versions[0].URL)
	}
	return PreferHTTPS(d.HLSDirect)
}

func PreferHTTPS(raw string) string {
	if strings.HasPrefix(strings.ToLower(raw), "http://") {
		return "https://" + raw[len("http://"):]
	}
	return raw
}

type FileEditParams struct {
	Title  string
	Descr  string
	CatID  string
	FldID  string
	Public string
	Adult  string
	Tags   string
}

type FolderListResult struct {
	Folders []Folder       `json:"folders"`
	Files   []FileListItem `json:"files"`
}

type Folder struct {
	Name  string     `json:"name"`
	FldID FlexString `json:"fld_id"`
	Code  string     `json:"code"`
}

type FolderCreateResult struct {
	FldID FlexString `json:"fld_id"`
}

type UploadFile struct {
	FileCode string `json:"filecode"`
	Filename string `json:"filename"`
	Status   string `json:"status"`
}

type UploadURLResult struct {
	FileCode string `json:"filecode"`
}

type URLUpload struct {
	RemoteURL string     `json:"remote_url"`
	Progress  FlexInt    `json:"progress"`
	Status    string     `json:"status"`
	FileCode  string     `json:"file_code"`
	FldID     FlexString `json:"fld_id"`
}

type FileListParams struct {
	FldID   string
	Title   string
	Created string
	Public  string
	Adult   string
	PerPage int
	Page    int
}

// FlexString accepts JSON strings or numbers.
type FlexString string

func (s FlexString) String() string { return string(s) }

func (s *FlexString) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*s = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*s = FlexString(v)
		return nil
	}
	*s = FlexString(strings.TrimSpace(string(b)))
	return nil
}

type FlexInt int

func (n FlexInt) Int() int { return int(n) }

func (n *FlexInt) UnmarshalJSON(b []byte) error {
	var s FlexString
	if err := s.UnmarshalJSON(b); err != nil {
		return err
	}
	if s == "" {
		*n = 0
		return nil
	}
	v, err := strconv.Atoi(string(s))
	if err != nil {
		return err
	}
	*n = FlexInt(v)
	return nil
}

type FlexInt64 int64

func (n FlexInt64) Int64() int64 { return int64(n) }

func (n *FlexInt64) UnmarshalJSON(b []byte) error {
	var s FlexString
	if err := s.UnmarshalJSON(b); err != nil {
		return err
	}
	if s == "" {
		*n = 0
		return nil
	}
	v, err := strconv.ParseInt(string(s), 10, 64)
	if err != nil {
		return err
	}
	*n = FlexInt64(v)
	return nil
}

func FormatBytes(n int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
		tb = gb * 1024
	)
	switch {
	case n >= tb:
		return fmt.Sprintf("%.2f TB", float64(n)/float64(tb))
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.2f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func FormatDuration(seconds string) string {
	sec, err := strconv.Atoi(strings.TrimSpace(seconds))
	if err != nil || sec < 0 {
		return seconds
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
