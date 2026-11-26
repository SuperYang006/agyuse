package store

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/i18n"
)

// ParseCCSwitch reads CC Switch's Antigravity account file,
// {"accounts": {"<id>": {"email", "credential"}}}, in file order, which a Go map would
// lose.
func ParseCCSwitch(data []byte) ([]Account, error) {
	var file struct {
		Accounts json.RawMessage `json:"accounts"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(file.Accounts))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New(i18n.T("unrecognized CC Switch account file", "无法识别 CC Switch 的账号文件"))
	}
	var accounts []Account
	for dec.More() {
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		var acc Account
		if err := dec.Decode(&acc); err != nil {
			return nil, err
		}
		if email, err := agy.Email(acc.Credential); err == nil {
			acc.Email = email
		}
		if acc.Email != "" && len(acc.Credential) > 0 {
			accounts = append(accounts, acc)
		}
	}
	return accounts, nil
}
