package cli

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
	"github.com/SuperYang006/agyuse/internal/store"
)

// ErrInterrupted reports that a running query was stopped by SIGINT or SIGTERM.
var ErrInterrupted = &i18n.Error{
	EN: "interrupted",
	ZH: "已中断",
}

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

	// Catch SIGINT/SIGTERM before starting loginSwap so defer order restores the
	// original login (after agy exits on cancellation) before signals are released.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
	authFailed := false
	for i := range accounts.List {
		if ctx.Err() != nil {
			return ErrInterrupted
		}
		acc := &accounts.List[i]
		problem := ""
		if needsQuery(i) {
			if pending {
				t.printPending(i, acc.Email)
			}
			var failedAuth bool
			if problem, failedAuth, err = a.queryAccount(ctx, acc, swap, cache); err != nil {
				return err
			}
			authFailed = authFailed || failedAuth
		}
		t.printAccount(i, acc.Email, cache, i == active, problem, pending && needsQuery(i))
	}
	if swap != nil {
		if err := swap.restore(); err != nil {
			return err
		}
	}
	a.printFooter(active, authFailed)

	if err := a.Dir.SaveAccounts(accounts); err != nil {
		return err
	}
	return a.Dir.SaveQuota(cache)
}

// queryAccount records the account's quota in cache, or returns why it could not.
// While other accounts are queried through swap, every account is logged in through it
// first, the active one too, since an earlier query leaves another account logged in.
// agy may refresh its tokens while querying, so the newer credential is kept.
func (a *App) queryAccount(ctx context.Context, acc *store.Account, swap *loginSwap, cache store.QuotaCache) (problem string, authFailed bool, err error) {
	if swap != nil {
		if err := swap.load(acc.Credential); err != nil {
			return "", false, err
		}
	}
	buckets, queryErr := a.QueryUsage(ctx)
	if ctx.Err() != nil || errors.Is(queryErr, context.Canceled) {
		return "", false, ErrInterrupted
	}
	// /usage does not say whose quota it reports, and other programs such as CC Switch
	// or the Antigravity app may replace agy's login meanwhile, so the result only
	// counts if the login still belongs to this account.
	cred, readErr := agy.ReadLogin()
	email := ""
	if readErr == nil {
		email, _ = agy.Email(cred)
	}
	if errors.Is(queryErr, agy.ErrAuthRequired) {
		// If agy cleared a rejected login while failing auth, the empty keyring is expected
		// and not another program's edit.
		if email != "" && !strings.EqualFold(email, acc.Email) {
			return i18n.T("login changed by another program", "登录被其他程序改动"), false, nil
		}
		return i18n.T("auth failed", "登录验证失败"), true, nil
	}
	if !strings.EqualFold(email, acc.Email) {
		return i18n.T("login changed by another program", "登录被其他程序改动"), false, nil
	}
	acc.Credential = cred
	if queryErr != nil {
		return i18n.T("query failed", "查询失败"), false, nil
	}
	cache[acc.Email] = store.QuotaEntry{At: a.Now(), Buckets: buckets}
	return "", false, nil
}

// loginSwap logs agy into other accounts for a while, because agy can only report the
// logged-in account's quota, and restores the original login afterwards. agy sessions
// started meanwhile may pick up the account being queried.
type loginSwap struct {
	original agy.Credential // nil when agy was logged out
	restored bool
}

func startLoginSwap() (*loginSwap, error) {
	original, err := agy.ReadLogin()
	if err != nil && !errors.Is(err, agy.ErrNotLoggedIn) {
		return nil, err
	}
	return &loginSwap{original: original}, nil
}

func (s *loginSwap) load(cred agy.Credential) error {
	if s.restored {
		return errors.New(i18n.T("the original agy login was already restored", "agy 原登录已恢复"))
	}
	return agy.WriteLogin(cred)
}

// restore puts the original login back; later calls do nothing.
func (s *loginSwap) restore() error {
	if s.restored {
		return nil
	}
	s.restored = true
	if s.original == nil {
		return agy.DeleteLogin()
	}
	return agy.WriteLogin(s.original)
}
