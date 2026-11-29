package cli

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
	"github.com/SuperYang006/agyuse/internal/store"
)

var columns = []struct{ id, en, zh string }{
	{"gemini-5h", "GEMINI 5H", "Gemini 5h"},
	{"gemini-weekly", "GEMINI WEEK", "Gemini 周"},
	{"3p-5h", "CLAUDE/GPT 5H", "Claude/GPT 5h"},
	{"3p-weekly", "CLAUDE/GPT WEEK", "Claude/GPT 周"},
}

// quotaWidth fits the widest quota cell, such as "65% 23h59m".
const quotaWidth = 10

type cell struct {
	text string
	pct  int // -1 when the cell is not a quota value
}

// table prints rows one at a time, so its column widths are fixed up front from the
// emails and the widest possible quota cell.
type table struct {
	app    *App
	widths []int
}

func (a *App) newTable(accounts *store.Accounts) *table {
	t := &table{app: a, widths: []int{1, len(fmt.Sprint(len(accounts.List))), displayWidth(i18n.T("ACCOUNT", "账号"))}}
	for _, acc := range accounts.List {
		t.widths[2] = max(t.widths[2], displayWidth(maskEmail(acc.Email)))
	}
	for _, c := range columns {
		t.widths = append(t.widths, max(quotaWidth, displayWidth(i18n.T(c.en, c.zh))))
	}
	return t
}

func (t *table) printHeader() {
	row := []cell{{"", -1}, {"#", -1}, {i18n.T("ACCOUNT", "账号"), -1}}
	for _, c := range columns {
		row = append(row, cell{i18n.T(c.en, c.zh), -1})
	}
	t.print(append(row, cell{i18n.T("UPDATED", "更新"), -1}))
}

// printPending shows a row while its account is queried; printAccount with replace
// overwrites it. Only used on a terminal.
func (t *table) printPending(i int, email string) {
	fmt.Fprint(t.app.Out, t.line([]cell{{"", -1}, {fmt.Sprint(i + 1), -1}, {maskEmail(email), -1}, {i18n.T("querying...", "查询中..."), -1}}))
}

// printAccount shows the cached quota; a non-empty problem replaces the update time.
func (t *table) printAccount(i int, email string, cache store.QuotaCache, active bool, problem string, replace bool) {
	mark := ""
	if active {
		mark = "*"
	}
	row := []cell{{mark, -1}, {fmt.Sprint(i + 1), -1}, {maskEmail(email), -1}}
	entry, cached := cache[email]
	now := t.app.Now()
	for _, c := range columns {
		if b, ok := entry.Buckets[c.id]; ok {
			text, pct := quotaCell(b, now)
			row = append(row, cell{text, pct})
		} else {
			row = append(row, cell{"", -1})
		}
	}
	status := i18n.T("never", "未查询")
	switch {
	case problem != "":
		status = problem
	case cached:
		status = ago(now.Sub(entry.At))
	}
	if replace {
		fmt.Fprint(t.app.Out, "\r\033[K")
	}
	t.print(append(row, cell{status, -1}))
}

func (t *table) print(row []cell) { fmt.Fprintln(t.app.Out, t.line(row)) }

// line pads every cell but the last to its column width.
func (t *table) line(row []cell) string {
	parts := make([]string, len(row))
	for i, c := range row {
		parts[i] = c.text
		if i < len(row)-1 {
			parts[i] += strings.Repeat(" ", max(0, t.widths[i]-displayWidth(c.text)))
		}
		if c.pct >= 0 && c.pct <= 50 {
			parts[i] = colorize(t.app.Out, parts[i], c.pct <= 20)
		}
	}
	return strings.TrimRight(strings.Join(parts, "  "), " ")
}

func (a *App) printUnsavedLogin(active int) {
	if active < 0 {
		if cred, err := agy.ReadLogin(); err == nil {
			if email, err := agy.Email(cred); err == nil {
				fmt.Fprintln(a.Out, i18n.T("agy is logged in with %s, which is not saved; run agyuse save to add it",
					"agy 当前登录的 %s 还没有保存，运行 agyuse save 添加", maskEmail(email)))
			}
		}
	}
}

func (a *App) printFooter(active int, authFailed bool) {
	a.printUnsavedLogin(active)
	fmt.Fprintln(a.Out, i18n.T("Remaining quota, then the time until it fully resets.", "百分比为剩余额度，后面是距离完全恢复的时间"))
	if authFailed {
		fmt.Fprintln(a.Out, i18n.T(
			"\"auth failed\" means refreshing the token hit a network error or the saved login expired (browser sign-in is blocked during queries).\nRetry with agyuse / agyuse -r first; if it keeps failing, run agyuse <n>, sign in again in agy (run /logout first if needed), then run agyuse save.",
			"「登录验证失败」可能是刷新令牌时网络抖动，或该账号的登录已失效（查询时已阻止自动弹出浏览器）。\n请先重试（agyuse / agyuse -r）；若仍失败，运行 agyuse <序号> 切到该账号，在 agy 中重新登录（必要时先 /logout），再运行 agyuse save。"))
	}
}

// quotaCell shows the remaining percentage and the time until the bucket fully
// resets; a bucket past its reset time is full again.
func quotaCell(b agy.Bucket, now time.Time) (string, int) {
	if !b.ResetTime.After(now) {
		return "100%", 100
	}
	pct := int(math.Floor(b.RemainingFraction * 100))
	if pct >= 100 {
		return "100%", 100
	}
	return fmt.Sprintf("%d%% %s", pct, untilReset(b.ResetTime.Sub(now))), pct
}

// untilReset rounds up to whole minutes so a pending reset never shows as 0m.
func untilReset(d time.Duration) string {
	minutes := int(d/time.Minute) + 1
	days, hours, mins := minutes/1440, minutes%1440/60, minutes%60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd%dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh%dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}

func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return i18n.T("just now", "刚刚")
	case d < time.Hour:
		return i18n.T("%dm ago", "%d 分钟前", int(d/time.Minute))
	case d < 24*time.Hour:
		return i18n.T("%dh ago", "%d 小时前", int(d/time.Hour))
	default:
		return i18n.T("%dd ago", "%d 天前", int(d/(24*time.Hour)))
	}
}

// displayWidth counts East Asian wide characters as two columns so tables with
// Chinese text line up.
func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case r >= 0x1100 && r <= 0x115F, r >= 0x2E80 && r <= 0xA4CF, r >= 0xAC00 && r <= 0xD7A3,
			r >= 0xF900 && r <= 0xFAFF, r >= 0xFE30 && r <= 0xFE4F, r >= 0xFF00 && r <= 0xFF60,
			r >= 0xFFE0 && r <= 0xFFE6:
			n += 2
		default:
			n++
		}
	}
	return n
}
