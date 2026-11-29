// Package cli implements the agyuse commands.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
	"github.com/SuperYang006/agyuse/internal/store"
)

// App holds the locations and the external boundaries (agy, clock, system language,
// output) so tests can replace them. The agy login itself is reached through the
// go-keyring provider, which tests replace with keyring.MockInit.
type App struct {
	Dir          store.Dir
	CCSwitchFile string
	QueryUsage   func(context.Context) (map[string]agy.Bucket, error)
	SystemLocale func() string
	Now          func() time.Time
	Out          io.Writer
	Err          io.Writer
	Version      string
}

const usageEN = `agyuse - switch Antigravity (agy CLI and desktop app) accounts and see their quota

Usage:
  agyuse                    list saved accounts with their quota: the active one (marked *)
                            queried live, the others from cache
  agyuse ls                 list saved accounts and the active one (*) without querying quota
  agyuse -r                 also re-query the inactive accounts one by one (slower)
  agyuse <n|text|next>      switch to account n, the account whose email contains
                            text, or the account after the active one
  agyuse save               save the account agy is currently logged in with
  agyuse rm <n|text>        forget a saved account
  agyuse import ccswitch    import the Antigravity accounts saved in CC Switch
  agyuse lang [en|zh|auto]  show or set the output language
  agyuse -v                 print the version

Accounts are stored in ~/.agyuse/accounts.json (plain text, readable only by you).
`

const usageZH = `agyuse - 切换 Antigravity（agy 命令行和桌面端）的账号并查看额度

用法：
  agyuse                    列出已保存的账号及额度：当前账号（标 *）实时查询，其他账号显示缓存
  agyuse ls                 快速列出已保存的账号及当前账号（标 *），不查询额度
  agyuse -r                 同时逐个重新查询其他账号，账号越多越慢
  agyuse <n|text|next>      切换到第 n 个账号、邮箱包含 text 的账号，或下一个账号
  agyuse save               保存 agy 当前登录的账号
  agyuse rm <n|text>        删除一个已保存的账号
  agyuse import ccswitch    导入 CC Switch 中保存的 Antigravity 账号
  agyuse lang [en|zh|auto]  查看或设置输出语言
  agyuse -v                 显示版本

账号保存在 ~/.agyuse/accounts.json（明文，仅当前用户可读）。
`

// Run executes one agyuse command line.
func (a *App) Run(args []string) error {
	if err := a.applyLang(); err != nil {
		return err
	}
	var err error
	switch {
	case len(args) == 0:
		err = a.show(false)
	case len(args) == 1 && args[0] == "ls":
		err = a.list()
	case len(args) == 1 && args[0] == "-r":
		err = a.show(true)
	case len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help"):
		fmt.Fprint(a.Out, i18n.T(usageEN, usageZH))
		return nil
	case len(args) == 1 && (args[0] == "-v" || args[0] == "--version"):
		fmt.Fprintln(a.Out, "agyuse", a.Version)
		return nil
	case len(args) <= 2 && args[0] == "lang":
		return a.lang(args[1:])
	case len(args) == 1 && args[0] == "save":
		err = a.save()
	case len(args) == 2 && args[0] == "rm":
		err = a.remove(args[1])
	case len(args) == 2 && args[0] == "import" && args[1] == "ccswitch":
		err = a.importCCSwitch()
	case len(args) == 1 && args[0] != "" && args[0][0] != '-':
		err = a.switchTo(args[0])
	default:
		return errors.New(i18n.T("unknown arguments; see agyuse -h", "无法识别的参数，用法见 agyuse -h"))
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(a.Out)
	fmt.Fprintln(a.Out, dim(a.Out, i18n.T(
		"agyuse: quota | agyuse ls: list | agyuse <n|text|next>: switch | agyuse -r: refresh all | agyuse save | agyuse -h: help",
		"用法：agyuse 查额度 | agyuse ls 列账号 | agyuse <序号|邮箱片段|next> 切换 | agyuse -r 刷新全部 | agyuse save 保存当前账号 | agyuse -h 帮助")))
	return nil
}
