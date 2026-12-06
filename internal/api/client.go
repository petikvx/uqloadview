package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL    string
	Key        string
	HTTPClient *http.Client
}

func New(baseURL, key string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		BaseURL: baseURL,
		Key:     key,
		HTTPClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (c *Client) AccountInfo(ctx context.Context) (*AccountInfo, error) {
	var info AccountInfo
	if err := c.get(ctx, "/account/info", nil, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (c *Client) AccountStats(ctx context.Context, lastDays int) ([]AccountStat, error) {
	q := url.Values{}
	if lastDays > 0 {
		q.Set("last", strconv.Itoa(lastDays))
	}
	var stats []AccountStat
	if err := c.get(ctx, "/account/stats", q, &stats); err != nil {
		return nil, err
	}
	return stats, nil
}

func (c *Client) FileList(ctx context.Context, p FileListParams) (*FileListResult, error) {
	q := url.Values{}
	if p.FldID != "" {
		q.Set("fld_id", p.FldID)
	}
	if p.Title != "" {
		q.Set("title", p.Title)
	}
	if p.Created != "" {
		q.Set("created", p.Created)
	}
	if p.Public != "" {
		q.Set("public", p.Public)
	}
	if p.Adult != "" {
		q.Set("adult", p.Adult)
	}
	if p.PerPage > 0 {
		q.Set("per_page", strconv.Itoa(p.PerPage))
	}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	var res FileListResult
	if err := c.get(ctx, "/file/list", q, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Client) FileInfo(ctx context.Context, codes ...string) ([]FileInfo, error) {
	if len(codes) == 0 {
		return nil, fmt.Errorf("file_code required")
	}
	q := url.Values{}
	q.Set("file_code", strings.Join(codes, ","))
	var res []FileInfo
	if err := c.get(ctx, "/file/info", q, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *Client) FileEdit(ctx context.Context, code string, p FileEditParams) error {
	q := url.Values{}
	q.Set("file_code", code)
	if p.Title != "" {
		q.Set("file_title", p.Title)
	}
	if p.Descr != "" {
		q.Set("file_descr", p.Descr)
	}
	if p.CatID != "" {
		q.Set("cat_id", p.CatID)
	}
	if p.FldID != "" {
		q.Set("file_fld_id", p.FldID)
	}
	if p.Public != "" {
		q.Set("file_public", p.Public)
	}
	if p.Adult != "" {
		q.Set("file_adult", p.Adult)
	}
	if p.Tags != "" {
		q.Set("tags", p.Tags)
	}
	return c.get(ctx, "/file/edit", q, nil)
}

func (c *Client) FileDirectLink(ctx context.Context, code, quality string, hls bool) (*DirectLink, error) {
	q := url.Values{}
	q.Set("file_code", code)
	if quality != "" {
		q.Set("q", quality)
	}
	if hls {
		q.Set("hls", "1")
	}
	var res DirectLink
	if err := c.get(ctx, "/file/direct_link", q, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Client) FileDelete(ctx context.Context, code string) error {
	q := url.Values{}
	q.Set("file_code", code)
	return c.get(ctx, "/file/delete", q, nil)
}

func (c *Client) FolderList(ctx context.Context, fldID string, includeFiles bool) (*FolderListResult, error) {
	q := url.Values{}
	if fldID != "" {
		q.Set("fld_id", fldID)
	}
	if includeFiles {
		q.Set("files", "1")
	}
	var res FolderListResult
	if err := c.get(ctx, "/folder/list", q, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Client) FolderCreate(ctx context.Context, name, parentID, descr string) (*FolderCreateResult, error) {
	q := url.Values{}
	q.Set("name", name)
	if parentID != "" {
		q.Set("parent_id", parentID)
	}
	if descr != "" {
		q.Set("descr", descr)
	}
	var res FolderCreateResult
	if err := c.get(ctx, "/folder/create", q, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Client) FolderEdit(ctx context.Context, fldID, name, parentID, descr string) error {
	q := url.Values{}
	q.Set("fld_id", fldID)
	if name != "" {
		q.Set("name", name)
	}
	if parentID != "" {
		q.Set("parent_id", parentID)
	}
	if descr != "" {
		q.Set("descr", descr)
	}
	return c.get(ctx, "/folder/edit", q, nil)
}

func (c *Client) UploadServer(ctx context.Context) (string, error) {
	var server string
	if err := c.get(ctx, "/upload/server", nil, &server); err != nil {
		return "", err
	}
	return strings.TrimSpace(server), nil
}

func (c *Client) UploadByURL(ctx context.Context, remoteURL, fldID, tags string) (*UploadURLResult, error) {
	q := url.Values{}
	q.Set("url", remoteURL)
	if fldID != "" {
		q.Set("fld_id", fldID)
	}
	if tags != "" {
		q.Set("tags", tags)
	}
	var res UploadURLResult
	if err := c.get(ctx, "/upload/url", q, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Client) URLUploads(ctx context.Context) ([]URLUpload, error) {
	var res []URLUpload
	if err := c.get(ctx, "/file/url_uploads", nil, &res); err != nil {
		return nil, err
	}
	return res, nil
}

type URLActions struct {
	RestartErrors bool
	DeleteErrors  bool
	DeleteAll     bool
	DeleteCode    string
}

func (c *Client) URLUploadActions(ctx context.Context, a URLActions) error {
	q := url.Values{}
	if a.RestartErrors {
		q.Set("restart_errors", "1")
	}
	if a.DeleteErrors {
		q.Set("delete_errors", "1")
	}
	if a.DeleteAll {
		q.Set("delete_all", "1")
	}
	if a.DeleteCode != "" {
		q.Set("delete_code", a.DeleteCode)
	}
	return c.get(ctx, "/file/url_actions", q, nil)
}

func (c *Client) FolderDelete(ctx context.Context, fldID string) error {
	q := url.Values{}
	q.Set("fld_id", fldID)
	return c.get(ctx, "/folder/delete", q, nil)
}

func (c *Client) get(ctx context.Context, path string, params url.Values, dest any) error {
	if c.Key == "" {
		return fmt.Errorf("api key is empty")
	}
	if params == nil {
		params = url.Values{}
	}
	params.Set("key", c.Key)

	u := c.BaseURL + path + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "uqloadview/1.0")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("http %d: %s", resp.StatusCode, truncate(string(body), 200))
	}

	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return fmt.Errorf("decode: %w (%s)", err, truncate(string(body), 200))
	}
	st := env.Status.Int()
	if st != 0 && st != 200 {
		return &APIError{Status: st, Msg: env.Msg}
	}
	if dest == nil || len(env.Result) == 0 || string(env.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Result, dest); err != nil {
		return fmt.Errorf("decode result: %w", err)
	}
	return nil
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
