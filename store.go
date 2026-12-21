package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed seeds/*.md
var seedFS embed.FS

var nameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

type Store struct {
	Dir string
}

func defaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".docxterminal"), nil
}

func OpenStore() (*Store, error) {
	dir, err := defaultDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	s := &Store{Dir: dir}

	if err := s.syncSeeds(); err != nil {
		fmt.Fprintln(os.Stderr, "warning: seed sync failed:", err)
	}
	return s, nil
}
func (s *Store) syncSeeds() error {
	entries, err := seedFS.ReadDir("seeds")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}

		dst := filepath.Join(s.Dir, e.Name())

		if _, err := os.Stat(dst); err == nil {
			continue
		}

		b, err := seedFS.ReadFile("seeds/" + e.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0644); err != nil {
			return err
		}
	}
	return nil
}

func sanitize(name string) (string, error) {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".md")
	if !nameRe.MatchString(name) {
		return "", fmt.Errorf("invalid name %q (use letters, numbers, . _ -)", name)
	}
	return name, nil
}

func (s *Store) path(name string) (string, error) {
	n, err := sanitize(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.Dir, n+".md"), nil
}

func (s *Store) List() ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		out = append(out, strings.TrimSuffix(e.Name(), ".md"))
	}
	sort.Strings(out)
	return out, nil
}

type Info struct {
	Name  string
	Title string
	Size  int64
}

func (s *Store) Info(name string) (Info, error) {
	p, err := s.path(name)
	if err != nil {
		return Info{}, err
	}
	fi, err := os.Stat(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Info{}, fmt.Errorf("%s: not found", name)
		}
		return Info{}, err
	}
	in := Info{
		Name: strings.TrimSuffix(filepath.Base(p), ".md"),
		Size: fi.Size(),
	}
	if b, err := os.ReadFile(p); err == nil {
		in.Title = firstHeading(string(b))
	}
	return in, nil
}

func firstHeading(src string) string {
	inFence := false
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "# "); ok {
			if t := strings.TrimSpace(rest); t != "" {
				return t
			}
		}
	}
	return ""
}

func (s *Store) Read(name string) (string, error) {
	p, err := s.path(name)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%s: not found", name)
		}
		return "", err
	}
	return string(b), nil
}

func (s *Store) Exists(name string) bool {
	p, err := s.path(name)
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

func (s *Store) Create(name string) error {
	p, err := s.path(name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); err == nil {
		return fmt.Errorf("%s: already exists", name)
	}
	n, _ := sanitize(name)
	body := "# " + n + "\n\n"
	return os.WriteFile(p, []byte(body), 0644)
}

func (s *Store) Delete(name string) error {
	p, err := s.path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: not found", name)
		}
		return err
	}
	return nil
}

func (s *Store) FilePath(name string) (string, error) {
	return s.path(name)
}
