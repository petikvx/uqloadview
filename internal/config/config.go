package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	appName     = "uqloadview"
	defaultBase = "https://uqload.vc/api"
	defaultYT   = "yt-dlp"
)

type Config struct {
	APIKey      string `json:"api_key"`
	BaseURL     string `json:"base_url"`
	DownloadDir string `json:"download_dir"`
	YTDLPPath   string `json:"ytdlp_path"`
	path        string `json:"-"`
}

func Default() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		BaseURL:     defaultBase,
		DownloadDir: filepath.Join(home, "Downloads", "uqload"),
		YTDLPPath:   defaultYT,
	}
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, appName, "config.json"), nil
}

func Load() (*Config, error) {
	cfg := Default()
	p, err := Path()
	if err != nil {
		return nil, err
	}
	cfg.path = p

	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			applyEnv(cfg)
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	applyEnv(cfg)
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBase
	}
	if cfg.YTDLPPath == "" {
		cfg.YTDLPPath = defaultYT
	}
	if cfg.DownloadDir == "" {
		home, _ := os.UserHomeDir()
		cfg.DownloadDir = filepath.Join(home, "Downloads", "uqload")
	}
	cfg.DownloadDir = expandHome(cfg.DownloadDir)
	return cfg, nil
}

func (c *Config) Save() error {
	if c.path == "" {
		p, err := Path()
		if err != nil {
			return err
		}
		c.path = p
	}
	if c.BaseURL == "" {
		c.BaseURL = defaultBase
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, append(data, '\n'), 0o600)
}

func (c *Config) RequireKey() error {
	if strings.TrimSpace(c.APIKey) == "" {
		return errors.New("API key missing: set UQLOAD_API_KEY or run `uqloadview config set-key`")
	}
	return nil
}

func applyEnv(c *Config) {
	if v := strings.TrimSpace(os.Getenv("UQLOAD_API_KEY")); v != "" {
		c.APIKey = v
	}
	if v := strings.TrimSpace(os.Getenv("UQLOAD_BASE_URL")); v != "" {
		c.BaseURL = v
	}
	if v := strings.TrimSpace(os.Getenv("UQLOAD_DOWNLOAD_DIR")); v != "" {
		c.DownloadDir = v
	}
	if v := strings.TrimSpace(os.Getenv("UQLOAD_YTDLP")); v != "" {
		c.YTDLPPath = v
	}
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return filepath.Join(home, p[2:])
	}
	return p
}
