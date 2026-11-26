package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Dir locates agyuse's files.
type Dir string

func (d Dir) AccountsFile() string { return filepath.Join(string(d), "accounts.json") }
func (d Dir) QuotaFile() string    { return filepath.Join(string(d), "quota.json") }
func (d Dir) ConfigFile() string   { return filepath.Join(string(d), "config.json") }

func (d Dir) LoadAccounts() (*Accounts, error) {
	s := &Accounts{}
	return s, readJSON(d.AccountsFile(), s)
}

func (d Dir) SaveAccounts(s *Accounts) error { return writeJSON(d.AccountsFile(), s) }

func (d Dir) LoadQuota() (QuotaCache, error) {
	c := QuotaCache{}
	return c, readJSON(d.QuotaFile(), &c)
}

func (d Dir) SaveQuota(c QuotaCache) error { return writeJSON(d.QuotaFile(), c) }

func (d Dir) LoadConfig() (Config, error) {
	var c Config
	return c, readJSON(d.ConfigFile(), &c)
}

func (d Dir) SaveConfig(c Config) error { return writeJSON(d.ConfigFile(), c) }

// readJSON leaves v unchanged when the file does not exist yet.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writeJSON replaces the file atomically. The directory is private and the file is
// created with mode 0600 because accounts.json holds refresh tokens.
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
