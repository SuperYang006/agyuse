package i18n

import "golang.org/x/sys/windows"

// SystemLocale prefers a POSIX locale variable (set by Git Bash or MSYS) and otherwise
// returns the Windows display language, such as "zh-CN".
func SystemLocale() string {
	if l := posixLocale(); l != "" {
		return l
	}
	if langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME); err == nil && len(langs) > 0 {
		return langs[0]
	}
	return ""
}
