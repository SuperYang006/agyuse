// Package i18n chooses between English and Chinese output.
package i18n

import (
	"fmt"
	"os"
	"strings"
)

// lang is "en" or "zh". The CLI sets it once per run, before producing output.
var lang = "en"

// SetChinese switches all later output to Chinese (true) or English (false).
func SetChinese(zh bool) {
	lang = "en"
	if zh {
		lang = "zh"
	}
}

func Chinese() bool { return lang == "zh" }

// T picks the English or Chinese text and formats it with args.
func T(en, zh string, args ...any) string {
	s := en
	if lang == "zh" {
		s = zh
	}
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// Error is a sentinel error whose message follows the output language when printed.
type Error struct{ EN, ZH string }

func (e *Error) Error() string { return T(e.EN, e.ZH) }

// IsChineseLocale reports whether a locale name such as "zh_CN.UTF-8" or "zh-Hans"
// is Chinese.
func IsChineseLocale(locale string) bool {
	return strings.HasPrefix(strings.ToLower(locale), "zh")
}

// posixLocale reads the POSIX locale variables in order of precedence.
func posixLocale() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}
