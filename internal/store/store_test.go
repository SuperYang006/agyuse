package store

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolve(t *testing.T) {
	s := &Accounts{List: []Account{{Email: "alice@x.com"}, {Email: "bob@x.com"}, {Email: "bobby@y.com"}}}
	cases := []struct {
		arg    string
		active int
		want   int
		err    bool
	}{
		{"2", 0, 1, false},
		{"4", 0, 0, true},
		{"next", 2, 0, false},
		{"next", -1, 0, false},
		{"ALICE", 0, 0, false},
		{"bob", 0, 0, true},
		{"y.com", 0, 2, false},
		{"carol", 0, 0, true},
	}
	for _, c := range cases {
		got, err := s.Resolve(c.arg, c.active)
		if (err != nil) != c.err || (!c.err && got != c.want) {
			t.Errorf("Resolve(%q, %d) = %d, %v", c.arg, c.active, got, err)
		}
	}
}

func TestAccountsFileIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions")
	}
	d := Dir(filepath.Join(t.TempDir(), ".agyuse"))
	if err := d.SaveAccounts(&Accounts{List: []Account{{Email: "a@x.com", Credential: []byte(`{}`)}}}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{string(d): 0o700, d.AccountsFile(): 0o600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s mode %v, want %v", path, info.Mode().Perm(), want)
		}
	}
}
