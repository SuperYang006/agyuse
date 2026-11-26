// Package agy reads and replaces the login of the Antigravity CLI and desktop app, and
// queries its quota.
package agy

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/zalando/go-keyring"

	"github.com/SuperYang006/agyuse/internal/i18n"
)

// The agy CLI and the desktop app share one login in the system keyring (macOS
// Keychain, Windows Credential Manager, Linux Secret Service) under this fixed service
// and user, written through the same go-keyring library used here.
const (
	service = "gemini"
	user    = "antigravity"
)

var ErrNotLoggedIn = &i18n.Error{
	EN: "agy is not logged in; run agy and sign in first",
	ZH: "agy 尚未登录，请先运行 agy 登录",
}

// Credential is agy's login blob, kept verbatim so fields agy adds later survive a
// save and restore.
type Credential = json.RawMessage

func ReadLogin() (Credential, error) {
	s, err := keyring.Get(service, user)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, ErrNotLoggedIn
	}
	if err != nil {
		return nil, keyringError(err)
	}
	return Credential(s), nil
}

func WriteLogin(cred Credential) error {
	if err := keyring.Set(service, user, string(cred)); err != nil {
		return keyringError(err)
	}
	return nil
}

// DeleteLogin logs agy out; it is a no-op when agy is not logged in.
func DeleteLogin() error {
	err := keyring.Delete(service, user)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return keyringError(err)
	}
	return nil
}

func keyringError(err error) error {
	return fmt.Errorf("%s: %w", i18n.T(
		"cannot access agy's login in the system keyring (on Linux this needs a Secret Service such as GNOME Keyring or KWallet)",
		"无法访问系统凭据存储中的 agy 登录信息（Linux 上需要 GNOME Keyring 或 KWallet 等 Secret Service）"), err)
}

// Email reads the Google account email from a credential.
func Email(cred Credential) (string, error) {
	var c struct {
		IDToken      string `json:"id_token"`
		IDTokenEmail string `json:"id_token_email"`
	}
	if err := json.Unmarshal(cred, &c); err != nil {
		return "", fmt.Errorf("%s: %w", i18n.T("unrecognized agy login format", "无法识别 agy 登录信息的格式"), err)
	}
	if c.IDTokenEmail != "" {
		return c.IDTokenEmail, nil
	}
	if parts := strings.Split(c.IDToken, "."); len(parts) == 3 {
		payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
		var claims struct {
			Email string `json:"email"`
		}
		if err == nil && json.Unmarshal(payload, &claims) == nil && claims.Email != "" {
			return claims.Email, nil
		}
	}
	return "", errors.New(i18n.T("agy's login does not contain an account email", "agy 登录信息中没有账号邮箱"))
}
