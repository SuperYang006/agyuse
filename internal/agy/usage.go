package agy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/SuperYang006/agyuse/internal/i18n"
)

// ErrAuthRequired reports that agy could not authenticate silently and tried to start
// interactive login (for example after a transient network error during token refresh,
// or because the saved refresh token is no longer valid).
var ErrAuthRequired = &i18n.Error{
	EN: "agy authentication failed; retry or sign in again",
	ZH: "agy 登录验证失败，请重试或重新登录",
}

// Bucket is one quota window, such as the Gemini 5-hour limit.
type Bucket struct {
	ID                string    `json:"id"`
	RemainingFraction float64   `json:"remaining_fraction"`
	ResetTime         time.Time `json:"reset_time"`
}

// QueryUsage runs agy's /usage command, which reports the logged-in account's quota
// without spending any, and returns the buckets by ID.
func QueryUsage(ctx context.Context) (map[string]Bucket, error) {
	return queryUsage(ctx, "agy", "--print", "/usage", "--output-format", "json")
}

func queryUsage(ctx context.Context, name string, args ...string) (map[string]Bucket, error) {
	queryCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var out bytes.Buffer
	watcher := &authPromptWatcher{cancel: cancel}
	cmd := exec.CommandContext(queryCtx, name, args...)
	cmd.Dir = os.TempDir()
	cmd.Env = nonInteractiveEnv(os.Environ())
	cmd.Stdout = &out
	cmd.Stderr = watcher
	detachCommand(cmd)
	cmd.WaitDelay = 3 * time.Second
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var resp struct {
		Status  string `json:"status"`
		Command struct {
			Data struct {
				Groups []struct {
					Buckets []Bucket `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil || len(resp.Command.Data.Groups) == 0 {
		if watcher.triggered() {
			return nil, ErrAuthRequired
		}
		if runErr != nil {
			return nil, fmt.Errorf("%s: %w", i18n.T("agy /usage failed", "agy /usage 执行失败"), runErr)
		}
		return nil, errors.New(i18n.T("agy /usage returned no quota (status %q)", "agy /usage 没有返回额度（状态 %q）", resp.Status))
	}
	buckets := map[string]Bucket{}
	for _, g := range resp.Command.Data.Groups {
		for _, b := range g.Buckets {
			buckets[b.ID] = b
		}
	}
	return buckets, nil
}

// nonInteractiveEnv tells agy it is running over SSH so it will not launch a local
// browser if silent authentication fails (on macOS, agy 1.5.16+ still reads the
// unlocked Keychain over SSH).
func nonInteractiveEnv(environ []string) []string {
	out := make([]string, 0, len(environ)+1)
	hasSSH := false
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if ok && strings.EqualFold(k, "SSH_CONNECTION") {
			if v == "" {
				continue
			}
			hasSSH = true
		}
		out = append(out, kv)
	}
	if !hasSSH {
		out = append(out, "SSH_CONNECTION=1")
	}
	return out
}

// authPromptWatcher watches agy's stderr and cancels the command as soon as agy falls
// back to interactive OAuth, instead of letting it wait 60s for a login callback.
type authPromptWatcher struct {
	mu     sync.Mutex
	tail   []byte
	seen   bool
	cancel context.CancelFunc
}

func (w *authPromptWatcher) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.seen {
		w.tail = append(w.tail, p...)
		if len(w.tail) > 4096 {
			w.tail = w.tail[len(w.tail)-4096:]
		}
		if looksLikeAuthPrompt(w.tail) {
			w.seen = true
			w.cancel()
		}
	}
	return len(p), nil
}

func (w *authPromptWatcher) triggered() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.seen
}

var authPromptMarkers = [][]byte{
	[]byte("authentication required"),
	[]byte("please visit the url to log in"),
	[]byte("accounts.google.com/o/oauth2/"),
	[]byte("paste the authorization code"),
}

func looksLikeAuthPrompt(b []byte) bool {
	lower := bytes.ToLower(b)
	for _, m := range authPromptMarkers {
		if bytes.Contains(lower, m) {
			return true
		}
	}
	return false
}
