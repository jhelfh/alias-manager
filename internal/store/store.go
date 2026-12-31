package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

const (
	FormatVersion  = 1
	DataFile       = "aliases.json"
	ExportFile     = "aliases.bash"
	GenerationFile = "generation"
	lockFile       = ".lock"
)

var ErrCorrupt = errors.New("storage file is corrupted")

type document struct {
	Version int     `json:"version"`
	Aliases []Alias `json:"aliases"`
}

type Store struct {
	dir string
}

func DefaultDir() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" || !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "alias-manager"), nil
}

func New(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) Dir() string {
	return s.dir
}

func (s *Store) path(name string) string {
	return filepath.Join(s.dir, name)
}

func (s *Store) Load() ([]Alias, error) {
	data, err := os.ReadFile(s.path(DataFile))
	if errors.Is(err, os.ErrNotExist) {
		return []Alias{}, nil
	}
	if err != nil {
		return nil, err
	}
	return decode(data, s.path(DataFile))
}

func decode(data []byte, path string) ([]Alias, error) {
	var doc document
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: %s: trailing data", ErrCorrupt, path)
	}
	if doc.Version != FormatVersion {
		return nil, fmt.Errorf("%w: %s: unsupported version %d", ErrCorrupt, path, doc.Version)
	}
	seen := make(map[string]bool, len(doc.Aliases))
	for _, a := range doc.Aliases {
		if err := a.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, path, err)
		}
		if seen[a.Name] {
			return nil, fmt.Errorf("%w: %s: duplicate alias %q", ErrCorrupt, path, a.Name)
		}
		seen[a.Name] = true
	}
	if doc.Aliases == nil {
		doc.Aliases = []Alias{}
	}
	return doc.Aliases, nil
}

func (s *Store) Update(fn func([]Alias) ([]Alias, error)) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	current, err := s.Load()
	if err != nil {
		return err
	}
	next, err := fn(append([]Alias(nil), current...))
	if err != nil {
		return err
	}
	if err := checkAll(next); err != nil {
		return err
	}
	sort.Slice(next, func(i, j int) bool { return next[i].Name < next[j].Name })
	data, err := json.MarshalIndent(document{Version: FormatVersion, Aliases: next}, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(s.path(DataFile), append(data, '\n')); err != nil {
		return err
	}
	return s.export(next)
}

func (s *Store) Sync() error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	aliases, err := s.Load()
	if err != nil {
		return err
	}
	return s.export(aliases)
}

func checkAll(list []Alias) error {
	seen := make(map[string]bool, len(list))
	for _, a := range list {
		if err := a.Validate(); err != nil {
			return err
		}
		if seen[a.Name] {
			return fmt.Errorf("%w: %q", ErrExists, a.Name)
		}
		seen[a.Name] = true
	}
	return nil
}

func (s *Store) export(list []Alias) error {
	if err := writeAtomic(s.path(ExportFile), []byte(Export(list))); err != nil {
		return err
	}
	gen := s.Generation() + 1
	return writeAtomic(s.path(GenerationFile), []byte(strconv.FormatUint(gen, 10)+"\n"))
}

func (s *Store) Generation() uint64 {
	data, err := os.ReadFile(s.path(GenerationFile))
	if err != nil {
		return 0
	}
	n, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (s *Store) lock() (func(), error) {
	f, err := os.OpenFile(s.path(lockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

func writeAtomic(path string, data []byte) error {
	return WriteAtomic(path, data, 0o600)
}

func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(name)
		}
	}()
	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
