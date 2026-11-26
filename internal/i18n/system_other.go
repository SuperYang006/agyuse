//go:build !windows

package i18n

// SystemLocale returns the user's locale from the POSIX locale variables.
func SystemLocale() string { return posixLocale() }
