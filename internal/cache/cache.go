package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Store struct {
	Version  int               `json:"version"`
	Packages map[string]string `json:"packages"`
}

func New() *Store {
	return &Store{
		Version:  1,
		Packages: make(map[string]string),
	}
}

func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return New(), nil
		}
		return nil, fmt.Errorf("reading cache: %w", err)
	}

	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("decoding cache: %w", err)
	}

	if store.Version != 1 {
		return nil, fmt.Errorf("unsupported cache version: %d", store.Version)
	}

	if store.Packages == nil {
		store.Packages = make(map[string]string)
	}

	return &store, nil
}

func (s *Store) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating cache directory: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding cache: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("writing cache: %w", err)
	}

	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replacing cache: %w", err)
	}

	return nil
}

func HashFiles(dir string, files []string) (string, error) {
	hash := sha256.New()

	sort.Strings(files)

	for _, name := range files {
		path := filepath.Join(dir, name)

		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("reading %s: %w", path, err)
		}

		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write(data)
		hash.Write([]byte{0})
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (s *Store) Get(importPath string) (string, bool) {
	hash, ok := s.Packages[importPath]
	return hash, ok
}

func (s *Store) Set(importPath string, hash string) {
	s.Packages[importPath] = hash
}
