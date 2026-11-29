// Command agyuse switches the Antigravity CLI (agy) and desktop app between saved
// Google accounts and shows the remaining quota of each one.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/cli"
	"github.com/SuperYang006/agyuse/internal/i18n"
	"github.com/SuperYang006/agyuse/internal/store"
)

// version is set by the release build.
var version = "dev"

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "agyuse:", err)
		os.Exit(1)
	}
	app := &cli.App{
		Dir:          store.Dir(filepath.Join(home, ".agyuse")),
		CCSwitchFile: filepath.Join(home, ".cc-switch", "agy_accounts.json"),
		QueryUsage:   agy.QueryUsage,
		SystemLocale: i18n.SystemLocale,
		Now:          time.Now,
		Out:          os.Stdout,
		Err:          os.Stderr,
		Version:      version,
	}
	if err := app.Run(os.Args[1:]); err != nil {
		if errors.Is(err, cli.ErrInterrupted) {
			fmt.Fprintln(os.Stderr)
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, "agyuse:", err)
		os.Exit(1)
	}
}
