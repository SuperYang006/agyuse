package cli

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
	"github.com/SuperYang006/agyuse/internal/store"
)

// show prints the saved accounts with their quota, one row as soon as it is known. The
// active account is queried live; an inactive one only with -r or when it was never
// queried, because an unused account's quota only recovers and its cached value stays
// meaningful.
func (a *App) show(all bool) error {
	accounts, err := a.Dir.LoadAccounts()
	if err != nil {
		return err
	}
	if len(accounts.List) == 0 {
		return store.ErrNoAccounts
	}
	cache, err := a.Dir.LoadQuota()
	if err != nil {
		return err
	}
	active, err := activeAccount(accounts)
	if err != nil {
		return err
	}
	needsQuery := func(i int) bool {
		_, cached := cache[accounts.List[i].Email]
		return i == active || all || !cached
	}

	var swap *loginSwap
	for i := range accounts.List {
		if i != active && needsQuery(i) {
			if swap, err = startLoginSwap(); err != nil {
				return err
			}
			defer swap.restore()
			break
		}
	}

	t := a.newTable(accounts)
	t.printHeader()
	pending := isTerminal(a.Out)
	for i := range accounts.List {
		acc := &accounts.List[i]
		failed := false
		if needsQuery(i) {
			if pending {
				t.printPending(i, acc.Email)
			}
			if failed, err = a.queryAccount(acc, i == active, swap, cache); err != nil {
				return err
			}
		}
		t.printAccount(i, acc.Email, cache, i == active, failed, pending && needsQuery(i))
	}
	if swap != nil {
		if err := swap.restore(); err != nil {
			return err
		}
	}
	a.printFooter(active)

	if err := a.Dir.SaveAccounts(accounts); err != nil {
		return err
	}
	return a.Dir.SaveQuota(cache)
}

// queryAccount records the account's quota in cache and reports whether the query
// failed. An inactive account is first logged in through swap; agy may refresh its
// tokens while querying, so the newer credential is kept.
func (a *App) queryAccount(acc *store.Account, active bool, swap *loginSwap, cache store.QuotaCache) (failed bool, err error) {
	if !active {
		if err := swap.load(acc.Credential); err != nil {
			return false, err
		}
	}
	buckets, queryErr := a.QueryUsage()
	if !active {
		if cred, err := agy.ReadLogin(); err == nil {
			if email, err := agy.Email(cred); err == nil && strings.EqualFold(email, acc.Email) {
				acc.Credential = cred
			}
		}
	}
	if queryErr != nil {
		return true, nil
	}
	cache[acc.Email] = store.QuotaEntry{At: a.Now(), Buckets: buckets}
	return false, nil
}

// loginSwap logs agy into other accounts for a while, because agy can only report the
// logged-in account's quota, and restores the original login afterwards, also on
// SIGINT/SIGTERM. agy sessions started meanwhile may pick up the account being queried.
type loginSwap struct {
	mu       sync.Mutex
	original agy.Credential // nil when agy was logged out
	restored bool
	sig      chan os.Signal
}

func startLoginSwap() (*loginSwap, error) {
	original, err := agy.ReadLogin()
	if err != nil && !errors.Is(err, agy.ErrNotLoggedIn) {
		return nil, err
	}
	s := &loginSwap{original: original, sig: make(chan os.Signal, 1)}
	signal.Notify(s.sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		if _, ok := <-s.sig; ok {
			s.restore()
			fmt.Fprintln(os.Stderr)
			os.Exit(130)
		}
	}()
	return s, nil
}

func (s *loginSwap) load(cred agy.Credential) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.restored {
		return errors.New(i18n.T("the original agy login was already restored", "agy 原登录已恢复"))
	}
	return agy.WriteLogin(cred)
}

// restore puts the original login back; later calls do nothing.
func (s *loginSwap) restore() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.restored {
		return nil
	}
	s.restored = true
	signal.Stop(s.sig)
	close(s.sig)
	if s.original == nil {
		return agy.DeleteLogin()
	}
	return agy.WriteLogin(s.original)
}
