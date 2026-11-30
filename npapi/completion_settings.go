package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type completionShortcut struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	URL           string `json:"url"`
	Enabled       bool   `json:"enabled"`
	UseJava       bool   `json:"useJava,omitempty"`
	JavaException bool   `json:"javaException,omitempty"`
}
type completionSettings struct {
	Version                 int                  `json:"version"`
	Language                string               `json:"language"`
	StartupMode             string               `json:"startupMode"`
	DefaultProfileID        string               `json:"defaultProfileId"`
	EnableFullBrowsing      bool                 `json:"enableFullBrowsing"`
	DefaultNavigationScope  string               `json:"defaultNavigationScope"`
	LegacyJavaCompatibility bool                 `json:"legacyJavaCompatibility,omitempty"`
	RememberSite            bool                 `json:"rememberSite"`
	LastProfileID           string               `json:"lastProfileId"`
	Shortcuts               []completionShortcut `json:"shortcuts"`
}

func defaultCompletionSettings() completionSettings {
	return completionSettings{Version: 1, Language: "mk", StartupMode: "application", DefaultNavigationScope: "default", DefaultProfileID: "ujp-etax", Shortcuts: []completionShortcut{{"ujp-etax", "eTax", "https://etax-fl.ujp.gov.mk/", true, false, false}, {"ujp-eservices", "e-UJP", "https://e-ujp.ujp.gov.mk/ureg/login.seam", true, false, false}}}
}

var shortcutID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func validateCompletionSettings(s completionSettings) error {
	if s.Version != 1 || (s.DefaultNavigationScope != "default" && s.DefaultNavigationScope != "full") || (s.DefaultNavigationScope == "full" && !s.EnableFullBrowsing) || (s.Language != "en" && s.Language != "mk") || (s.StartupMode != "application" && s.StartupMode != "browser") || len(s.Shortcuts) > 50 {
		return errors.New("invalid settings")
	}
	ids := map[string]bool{}
	enabled := map[string]bool{}
	for _, v := range s.Shortcuts {
		u, e := url.Parse(v.URL)
		if !shortcutID.MatchString(v.ID) || ids[v.ID] || strings.TrimSpace(v.Label) == "" || len(v.Label) > 160 || len(v.URL) > 2048 || strings.ContainsAny(v.Label, "\r\n\x00") || e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Opaque != "" || strings.ContainsAny(v.URL, "\r\n\t\\") {
			return errors.New("invalid or duplicate website shortcut")
		}
		if v.JavaException && !v.UseJava {
			return errors.New("Java exception requires explicit Java permission")
		}
		if v.UseJava {
			if v.ID == "ujp-etax" || v.ID == "ujp-eservices" {
				return errors.New("Reserved UJP shortcut ID; add a new shortcut for custom Java")
			}
			if _, err := customJavaOrigin(v.URL); err != nil {
				return err
			}
		}
		ids[v.ID] = true
		enabled[v.ID] = v.Enabled
	}
	for _, id := range []string{s.DefaultProfileID, s.LastProfileID} {
		if id != "" && !enabled[id] {
			return errors.New("selected shortcut must be enabled")
		}
	}
	return nil
}
func decodeCompletionSettings(r io.Reader) (completionSettings, error) {
	var s completionSettings
	d := json.NewDecoder(io.LimitReader(r, 128<<10))
	d.DisallowUnknownFields()
	if e := d.Decode(&s); e != nil {
		return s, e
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return s, errors.New("trailing settings content")
	}
	return s, validateCompletionSettings(s)
}

type settingsStore struct {
	mu    sync.Mutex
	path  string
	value completionSettings
}

func newSettingsStore(path string) (*settingsStore, error) {
	s := &settingsStore{path: path, value: defaultCompletionSettings()}
	f, e := os.Open(path)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	s.value, e = decodeCompletionSettings(f)
	return s, e
}
func (s *settingsStore) get() completionSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.value
	v.Shortcuts = append([]completionShortcut{}, v.Shortcuts...)
	return v
}

// Scope changes are serialized with settings saves and never enable full browsing implicitly.
func (s *settingsStore) selectScope(scope string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.value
	v.DefaultNavigationScope = scope
	return s.saveLocked(v)
}
func (s *settingsStore) save(v completionSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(v)
}
func (s *settingsStore) saveLocked(v completionSettings) error {
	if e := validateCompletionSettings(v); e != nil {
		return e
	}
	if e := os.MkdirAll(filepath.Dir(s.path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(s.path), ".settings-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e != nil {
		return e
	}
	if e = os.Rename(f.Name(), s.path); e != nil {
		return e
	}
	s.value = v
	return nil
}

// Full browsing cannot start Java in place; select an explicitly configured site for the next clean launch.
func (s *settingsStore) selectJavaShortcut(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.value
	for _, p := range v.Shortcuts {
		if p.ID == id && p.Enabled && (p.UseJava || canonicalInstitution(p.URL)) {
			v.DefaultNavigationScope = "default"
			v.DefaultProfileID = id
			v.LastProfileID = id
			v.StartupMode = "browser"
			return s.saveLocked(v)
		}
	}
	return errors.New("Unknown or disabled Java shortcut")
}
