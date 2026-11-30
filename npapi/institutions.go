package main

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type institution struct {
	ID      string   `json:"id"`
	URL     string   `json:"entry_url"`
	Origins []string `json:"ui_origins"`
	Schema  int      `json:"schema_version"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func readInstitution(b []byte) (i institution, e error) {
	if e = json.Unmarshal(b, &i); e != nil {
		return
	}
	u, err := url.Parse(i.URL)
	if err != nil || i.Schema != 1 || !validID.MatchString(i.ID) || u.Scheme != "https" || u.Hostname() == "" || u.Host != u.Hostname() || u.User != nil || u.Fragment != "" || u.RawQuery != "" || len(i.Origins) != 1 || i.Origins[0] != "https://"+u.Host {
		e = errors.New("invalid institution profile")
	}
	return
}
func desktopInstitutions(root string) ([]institution, error) {
	var out []institution
	seen := map[string]bool{}
	add := func(b []byte) error {
		i, e := readInstitution(b)
		if e != nil {
			return e
		}
		if seen[i.ID] {
			return errors.New("duplicate institution ID")
		}
		seen[i.ID] = true
		out = append(out, i)
		return nil
	}
	for _, n := range []string{"assets/ujp-etax.json", "assets/ujp-eservices.json"} {
		b, e := assets.ReadFile(n)
		if e != nil {
			return nil, e
		}
		if e = add(b); e != nil {
			return nil, e
		}
	}
	// An operator may explicitly place additional display-only profiles here.
	// No data field in a profile can activate live navigation.
	if root == "" {
		return out, nil
	}
	d := filepath.Join(root, "approved-institutions")
	files, e := os.ReadDir(d)
	if os.IsNotExist(e) {
		return out, nil
	}
	if e != nil {
		return nil, e
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		info, e := f.Info()
		if e != nil {
			return nil, e
		}
		if !info.Mode().IsRegular() || info.Size() > 65536 {
			return nil, errors.New("invalid approved profile file")
		}
		b, e := os.ReadFile(filepath.Join(d, f.Name()))
		if e != nil {
			return nil, e
		}
		if e = add(b); e != nil {
			return nil, e
		}
	}
	return out, nil
}
func saveSelection(root, id string) error {
	if root == "" {
		return nil
	}
	f, e := os.CreateTemp(root, ".institution-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, w := f.WriteString(id + "\n")
	c := f.Close()
	if w != nil || c != nil {
		return errors.Join(w, c)
	}
	return os.Rename(f.Name(), filepath.Join(root, "selected-institution.txt"))
}
