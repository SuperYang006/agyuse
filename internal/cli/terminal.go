package cli

import (
	"io"
	"os"
)

func colorize(w io.Writer, s string, red bool) string {
	if !colorEnabled(w) {
		return s
	}
	code := "33"
	if red {
		code = "31"
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func dim(w io.Writer, s string) string {
	if !colorEnabled(w) {
		return s
	}
	return "\033[2m" + s + "\033[0m"
}

func colorEnabled(w io.Writer) bool { return os.Getenv("NO_COLOR") == "" && isTerminal(w) }

// isTerminal reports whether w is a terminal that understands ANSI escapes.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && enableVirtualTerminal(f)
}
