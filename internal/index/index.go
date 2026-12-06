package index

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Record struct {
	Code     string    `json:"code"`
	Path     string    `json:"path"`
	Complete bool      `json:"complete"`
	Bytes    int64     `json:"bytes"`
	Updated  time.Time `json:"updated"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	items map[string]Record
}

func Open() (*Store, error) {
	dir, err := dataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{
		path:  filepath.Join(dir, "downloads.json"),
		items: map[string]Record{},
	}
	_ = s.load()
	return s, nil
}

func (s *Store) Get(code string) (Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.items[code]
	if !ok {
		return Record{}, false
	}
	if r.Path != "" {
		if st, err := os.Stat(r.Path); err == nil && !st.IsDir() {
			r.Bytes = st.Size()
			if strings.HasSuffix(r.Path, ".part") {
				r.Complete = false
			}
		} else {
			r.Complete = false
		}
	}
	return r, true
}

func (s *Store) IsComplete(code string) bool {
	r, ok := s.Get(code)
	return ok && r.Complete && r.Path != ""
}

func (s *Store) Put(r Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Updated.IsZero() {
		r.Updated = time.Now()
	}
	s.items[r.Code] = r
	_ = s.saveLocked()
}

func (s *Store) ScanDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		code := codeFromName(name)
		if code == "" {
			continue
		}
		full := filepath.Join(dir, name)
		st, err := e.Info()
		if err != nil {
			continue
		}
		complete := !strings.HasSuffix(name, ".part")
		cur, ok := s.items[code]
		if ok && cur.Complete && !complete {
			continue
		}
		s.items[code] = Record{
			Code:     code,
			Path:     full,
			Complete: complete,
			Bytes:    st.Size(),
			Updated:  time.Now(),
		}
	}
	_ = s.saveLocked()
}

func codeFromName(name string) string {
	// "Title [filecode].mp4" or "...filecode.part"
	i := strings.LastIndex(name, "[")
	j := strings.LastIndex(name, "]")
	if i >= 0 && j > i {
		return name[i+1 : j]
	}
	return ""
}

func dataDir() (string, error) {
	if v := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); v != "" {
		return filepath.Join(v, "uqloadview"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "uqloadview"), nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var items map[string]Record
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	if items != nil {
		s.items = items
	}
	return nil
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, append(data, '\n'), 0o600)
}
