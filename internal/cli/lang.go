package cli

import (
	"errors"
	"fmt"

	"github.com/SuperYang006/agyuse/internal/i18n"
)

// applyLang uses the language set with agyuse lang, otherwise the system's.
func (a *App) applyLang() error {
	cfg, err := a.Dir.LoadConfig()
	if err != nil {
		return err
	}
	switch cfg.Lang {
	case "en", "zh":
		i18n.SetChinese(cfg.Lang == "zh")
	default:
		i18n.SetChinese(i18n.IsChineseLocale(a.SystemLocale()))
	}
	return nil
}

func (a *App) lang(args []string) error {
	cfg, err := a.Dir.LoadConfig()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		source := i18n.T("set with agyuse lang", "通过 agyuse lang 设置")
		if cfg.Lang == "" {
			source = i18n.T("from the system language", "跟随系统语言")
		}
		fmt.Fprintln(a.Out, i18n.T("Language: English (%s)", "语言：中文（%s）", source))
		return nil
	}
	switch args[0] {
	case "en", "zh":
		cfg.Lang = args[0]
	case "auto":
		cfg.Lang = ""
	default:
		return errors.New(i18n.T("unknown language %q; use en, zh or auto", "不支持的语言 %q，可选 en、zh、auto", args[0]))
	}
	if err := a.Dir.SaveConfig(cfg); err != nil {
		return err
	}
	if err := a.applyLang(); err != nil {
		return err
	}
	if cfg.Lang == "" {
		fmt.Fprintln(a.Out, i18n.T("Language now follows the system: English", "语言已改为跟随系统：中文"))
	} else {
		fmt.Fprintln(a.Out, i18n.T("Language set to English", "语言已设置为中文"))
	}
	return nil
}
