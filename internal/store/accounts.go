// Package store keeps agyuse's files in ~/.agyuse: the saved accounts, the quota cache
// and the settings.
package store

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
)

// Account is one saved Google account and its agy credential, which includes the
// refresh token.
type Account struct {
	Email      string         `json:"email"`
	Credential agy.Credential `json:"credential"`
}

// Accounts is the content of accounts.json, in the order the user sees.
type Accounts struct {
	List []Account `json:"accounts"`
}

// QuotaCache maps an account email to its last queried quota.
type QuotaCache map[string]QuotaEntry

type QuotaEntry struct {
	At      time.Time             `json:"at"`
	Buckets map[string]agy.Bucket `json:"buckets"`
}

// Config holds the settings changed with agyuse commands.
type Config struct {
	Lang string `json:"lang,omitempty"` // "en", "zh", or empty to follow the system
}

var ErrNoAccounts = &i18n.Error{
	EN: "no saved accounts; log in with agy and run agyuse save, or run agyuse import ccswitch",
	ZH: "还没有保存任何账号：先用 agy 登录后运行 agyuse save，或运行 agyuse import ccswitch",
}

// Index returns the position of the account with this email, or -1.
func (s *Accounts) Index(email string) int {
	for i, acc := range s.List {
		if strings.EqualFold(acc.Email, email) {
			return i
		}
	}
	return -1
}

// Put adds the account or replaces the credential of the saved account with that email.
func (s *Accounts) Put(email string, cred agy.Credential) (index int, added bool) {
	if i := s.Index(email); i >= 0 {
		s.List[i].Credential = cred
		return i, false
	}
	s.List = append(s.List, Account{Email: email, Credential: cred})
	return len(s.List) - 1, true
}

// Resolve finds the account selected by a 1-based number, "next", or a unique email
// fragment. active is -1 when agy's login is not a saved account.
func (s *Accounts) Resolve(arg string, active int) (int, error) {
	n := len(s.List)
	if n == 0 {
		return 0, ErrNoAccounts
	}
	if arg == "next" {
		return (active + 1) % n, nil
	}
	if num, err := strconv.Atoi(arg); err == nil {
		if num < 1 || num > n {
			return 0, errors.New(i18n.T("no account #%d; choose 1-%d", "没有第 %d 个账号，可选 1-%d", num, n))
		}
		return num - 1, nil
	}
	match := -1
	for i, acc := range s.List {
		if strings.Contains(strings.ToLower(acc.Email), strings.ToLower(arg)) {
			if match >= 0 {
				return 0, errors.New(i18n.T("%q matches more than one account", "%q 匹配到多个账号", arg))
			}
			match = i
		}
	}
	if match < 0 {
		return 0, errors.New(i18n.T("no account email contains %q", "没有邮箱包含 %q 的账号", arg))
	}
	return match, nil
}
