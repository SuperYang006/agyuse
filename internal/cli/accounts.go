package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
	"github.com/SuperYang006/agyuse/internal/store"
)

// activeAccount returns the saved account agy is logged in with, or -1. A matching
// saved credential is replaced by agy's current one, which holds the latest tokens.
func activeAccount(s *store.Accounts) (int, error) {
	cred, err := agy.ReadLogin()
	if errors.Is(err, agy.ErrNotLoggedIn) {
		return -1, nil
	}
	if err != nil {
		return -1, err
	}
	email, err := agy.Email(cred)
	if err != nil {
		return -1, nil
	}
	i := s.Index(email)
	if i >= 0 {
		s.List[i].Credential = cred
	}
	return i, nil
}

// list prints saved accounts and marks the active one without querying quota.
func (a *App) list() error {
	accounts, err := a.Dir.LoadAccounts()
	if err != nil {
		return err
	}
	if len(accounts.List) == 0 {
		return store.ErrNoAccounts
	}
	active, err := activeAccount(accounts)
	if err != nil {
		return err
	}
	numWidth := len(fmt.Sprint(len(accounts.List)))
	for i, acc := range accounts.List {
		mark := " "
		if i == active {
			mark = "*"
		}
		fmt.Fprintf(a.Out, "%s  %-*d  %s\n", mark, numWidth, i+1, maskEmail(acc.Email))
	}
	a.printUnsavedLogin(active)
	return nil
}

func (a *App) switchTo(arg string) error {
	accounts, err := a.Dir.LoadAccounts()
	if err != nil {
		return err
	}
	active, err := activeAccount(accounts)
	if err != nil {
		return err
	}
	target, err := accounts.Resolve(arg, active)
	if err != nil {
		return err
	}
	email := maskEmail(accounts.List[target].Email)
	if target == active {
		fmt.Fprintln(a.Out, i18n.T("agy is already using %s", "agy 当前已经是 %s，无需切换", email))
		return nil
	}
	if err := agy.WriteLogin(accounts.List[target].Credential); err != nil {
		return err
	}
	// Persist the latest tokens of the account being left.
	if err := a.Dir.SaveAccounts(accounts); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, i18n.T("agy now uses %s (restart running agy sessions and the Antigravity app)",
		"agy 已切换到 %s（正在运行的 agy 会话和 Antigravity 桌面端需要重启）", email))
	return nil
}

func (a *App) save() error {
	accounts, err := a.Dir.LoadAccounts()
	if err != nil {
		return err
	}
	cred, err := agy.ReadLogin()
	if err != nil {
		return err
	}
	email, err := agy.Email(cred)
	if err != nil {
		return err
	}
	i, added := accounts.Put(email, cred)
	if err := a.Dir.SaveAccounts(accounts); err != nil {
		return err
	}
	if added {
		fmt.Fprintln(a.Out, i18n.T("Saved %s as #%d", "已保存 %s，序号 %d", maskEmail(email), i+1))
	} else {
		fmt.Fprintln(a.Out, i18n.T("Updated #%d %s", "已更新第 %d 个账号 %s", i+1, maskEmail(email)))
	}
	return nil
}

func (a *App) remove(arg string) error {
	if arg == "next" {
		return errors.New(i18n.T("choose the account to remove by number or email", "请用序号或邮箱指定要删除的账号"))
	}
	accounts, err := a.Dir.LoadAccounts()
	if err != nil {
		return err
	}
	i, err := accounts.Resolve(arg, -1)
	if err != nil {
		return err
	}
	email := accounts.List[i].Email
	accounts.List = append(accounts.List[:i], accounts.List[i+1:]...)
	if err := a.Dir.SaveAccounts(accounts); err != nil {
		return err
	}
	if cache, err := a.Dir.LoadQuota(); err == nil {
		delete(cache, email)
		if err := a.Dir.SaveQuota(cache); err != nil {
			return err
		}
	}
	fmt.Fprintln(a.Out, i18n.T("Removed %s; agy's current login is unchanged", "已删除 %s，agy 当前的登录不受影响", maskEmail(email)))
	return nil
}

// importCCSwitch copies the Antigravity accounts from CC Switch, keeping its order, and
// refreshes the credential of accounts already saved.
func (a *App) importCCSwitch() error {
	data, err := os.ReadFile(a.CCSwitchFile)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New(i18n.T("no CC Switch Antigravity accounts found at %s", "在 %s 没有找到 CC Switch 的 Antigravity 账号", a.CCSwitchFile))
	}
	if err != nil {
		return err
	}
	imported, err := store.ParseCCSwitch(data)
	if err != nil {
		return fmt.Errorf("%s: %w", a.CCSwitchFile, err)
	}
	accounts, err := a.Dir.LoadAccounts()
	if err != nil {
		return err
	}
	added := 0
	for _, acc := range imported {
		if _, isNew := accounts.Put(acc.Email, acc.Credential); isNew {
			added++
		}
	}
	if err := a.Dir.SaveAccounts(accounts); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, i18n.T("Imported %d accounts from CC Switch (%d new, %d updated)",
		"已从 CC Switch 导入 %d 个账号（新增 %d 个，更新 %d 个）", len(imported), added, len(imported)-added))
	return nil
}

func maskEmail(email string) string {
	user, domain, _ := strings.Cut(email, "@")
	if len(user) > 3 {
		user = user[:3]
	}
	return user + "***@" + domain
}
