package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/SuperYang006/agyuse/internal/agy"
	"github.com/SuperYang006/agyuse/internal/store"
)

var testNow = time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

func cred(email, refresh string) agy.Credential {
	return agy.Credential(`{"token":{"access_token":"a","refresh_token":"` + refresh + `"},"auth_method":"consumer","id_token_email":"` + email + `"}`)
}

func account(email, refresh string) store.Account {
	return store.Account{Email: email, Credential: cred(email, refresh)}
}

// newApp returns an App on a temporary directory with an in-memory keyring in place of
// the real agy login. Its quota query reports a half-used Gemini 5h bucket for
// whichever account agy is logged in with, and fails for emails starting with "broken".
func newApp(t *testing.T, accounts ...store.Account) (*App, *bytes.Buffer) {
	t.Helper()
	keyring.MockInit()
	dir := t.TempDir()
	out := &bytes.Buffer{}
	app := &App{
		Dir:          store.Dir(filepath.Join(dir, ".agyuse")),
		CCSwitchFile: filepath.Join(dir, "agy_accounts.json"),
		SystemLocale: func() string { return "en_US.UTF-8" },
		Now:          func() time.Time { return testNow },
		Out:          out,
		Err:          &bytes.Buffer{},
		QueryUsage: func(context.Context) (map[string]agy.Bucket, error) {
			email := loggedInEmail(t)
			if strings.HasPrefix(email, "broken") {
				return nil, errors.New("agy failed")
			}
			return map[string]agy.Bucket{"gemini-5h": {ID: "gemini-5h", RemainingFraction: 0.5, ResetTime: testNow.Add(time.Hour)}}, nil
		},
	}
	if len(accounts) > 0 {
		if err := app.Dir.SaveAccounts(&store.Accounts{List: accounts}); err != nil {
			t.Fatal(err)
		}
	}
	return app, out
}

func loggedInEmail(t *testing.T) string {
	t.Helper()
	c, err := agy.ReadLogin()
	if err != nil {
		t.Fatal(err)
	}
	email, err := agy.Email(c)
	if err != nil {
		t.Fatal(err)
	}
	return email
}

func savedAccounts(t *testing.T, app *App) []store.Account {
	t.Helper()
	accounts, err := app.Dir.LoadAccounts()
	if err != nil {
		t.Fatal(err)
	}
	return accounts.List
}

func TestSwitchKeepsLatestTokensOfAccountLeft(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "old-a"), account("b@x.com", "b"))
	// agy refreshed account a's tokens since it was saved.
	agy.WriteLogin(cred("a@x.com", "new-a"))

	if err := app.Run([]string{"2"}); err != nil {
		t.Fatal(err)
	}
	if got := loggedInEmail(t); got != "b@x.com" {
		t.Fatalf("logged in with %s, want b@x.com", got)
	}
	if saved := savedAccounts(t, app); !strings.Contains(string(saved[0].Credential), "new-a") {
		t.Fatalf("account left kept stale tokens: %s", saved[0].Credential)
	}
	if !strings.Contains(out.String(), "agy now uses b***@x.com") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestSwitchToActiveAccountLeavesLoginAlone(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "old-a"))
	agy.WriteLogin(cred("a@x.com", "new-a"))

	if err := app.Run([]string{"1"}); err != nil {
		t.Fatal(err)
	}
	if c, _ := agy.ReadLogin(); !strings.Contains(string(c), "new-a") {
		t.Fatalf("active login was overwritten: %s", c)
	}
	if !strings.Contains(out.String(), "already using") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestRefreshAllRestoresOriginalLogin(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "a"), account("broken@x.com", "c"), account("b@x.com", "b"))
	agy.WriteLogin(cred("b@x.com", "b"))

	if err := app.Run([]string{"-r"}); err != nil {
		t.Fatal(err)
	}
	if got := loggedInEmail(t); got != "b@x.com" {
		t.Fatalf("login not restored: %s", got)
	}
	if cache, _ := app.Dir.LoadQuota(); cache["a@x.com"].Buckets == nil {
		t.Fatal("inactive account a was not queried")
	}
	lines := strings.Split(out.String(), "\n")
	if !strings.HasPrefix(lines[3], "*  3") || !strings.Contains(lines[2], "query failed") {
		t.Fatalf("unexpected table:\n%s", out)
	}
	if strings.Contains(out.String(), "browser sign-in is blocked") {
		t.Fatalf("unexpected auth-failure hint for generic query error:\n%s", out)
	}
}

func TestRefreshAllQueriesActiveAccountWithItsOwnLogin(t *testing.T) {
	app, _ := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	agy.WriteLogin(cred("b@x.com", "b"))
	remaining := map[string]float64{"a@x.com": 0.2, "b@x.com": 0.7}
	app.QueryUsage = func(context.Context) (map[string]agy.Bucket, error) {
		return map[string]agy.Bucket{"gemini-5h": {ID: "gemini-5h", RemainingFraction: remaining[loggedInEmail(t)]}}, nil
	}

	if err := app.Run([]string{"-r"}); err != nil {
		t.Fatal(err)
	}
	cache, _ := app.Dir.LoadQuota()
	for email, want := range remaining {
		if got := cache[email].Buckets["gemini-5h"].RemainingFraction; got != want {
			t.Errorf("%s recorded %v, want %v", email, got, want)
		}
	}
	if got := loggedInEmail(t); got != "b@x.com" {
		t.Fatalf("login not restored: %s", got)
	}
}

func TestRefreshAllRestoresLoggedOutState(t *testing.T) {
	app, _ := newApp(t, account("a@x.com", "a"))

	if err := app.Run([]string{"-r"}); err != nil {
		t.Fatal(err)
	}
	if _, err := agy.ReadLogin(); !errors.Is(err, agy.ErrNotLoggedIn) {
		t.Fatalf("expected agy to be logged out again, got %v", err)
	}
}

func TestRefreshAllDropsQuotaWhenAnotherProgramChangesLogin(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	agy.WriteLogin(cred("a@x.com", "a"))
	query := app.QueryUsage
	app.QueryUsage = func(ctx context.Context) (map[string]agy.Bucket, error) {
		if loggedInEmail(t) == "b@x.com" {
			// CC Switch puts account a back while agy runs for b.
			agy.WriteLogin(cred("a@x.com", "a"))
		}
		return query(ctx)
	}

	if err := app.Run([]string{"-r"}); err != nil {
		t.Fatal(err)
	}
	cache, _ := app.Dir.LoadQuota()
	if _, ok := cache["b@x.com"]; ok {
		t.Fatalf("recorded quota for b from another login: %+v", cache["b@x.com"])
	}
	if saved := savedAccounts(t, app); strings.Contains(string(saved[1].Credential), "a@x.com") {
		t.Fatal("account b was saved with account a's credential")
	}
	if !strings.Contains(strings.Split(out.String(), "\n")[2], "login changed by another program") {
		t.Fatalf("unexpected table:\n%s", out)
	}
}

func TestRefreshAllReportsAuthFailureEvenWhenLoginCleared(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	agy.WriteLogin(cred("b@x.com", "b"))
	query := app.QueryUsage
	app.QueryUsage = func(ctx context.Context) (map[string]agy.Bucket, error) {
		if loggedInEmail(t) == "a@x.com" {
			// agy deletes the keyring entry when a refresh token is definitively rejected.
			agy.DeleteLogin()
			return nil, agy.ErrAuthRequired
		}
		return query(ctx)
	}

	if err := app.Run([]string{"-r"}); err != nil {
		t.Fatal(err)
	}
	if got := loggedInEmail(t); got != "b@x.com" {
		t.Fatalf("login not restored: %s", got)
	}
	if saved := savedAccounts(t, app); !strings.Contains(string(saved[0].Credential), `"a"`) {
		t.Fatalf("account a credential was clobbered: %s", saved[0].Credential)
	}
	rowA := strings.Split(out.String(), "\n")[1]
	if !strings.Contains(rowA, "auth failed") {
		t.Fatalf("expected auth failed for a, got:\n%s", out)
	}
	if !strings.Contains(out.String(), "browser sign-in is blocked") || !strings.Contains(out.String(), "agyuse save") {
		t.Fatalf("expected auth-failure footer hint, got:\n%s", out)
	}
}

func TestRefreshAllRestoresLoginOnInterrupt(t *testing.T) {
	app, _ := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	agy.WriteLogin(cred("b@x.com", "b"))
	app.QueryUsage = func(context.Context) (map[string]agy.Bucket, error) {
		return nil, context.Canceled
	}

	if err := app.Run([]string{"-r"}); !errors.Is(err, ErrInterrupted) {
		t.Fatalf("got err=%v, want ErrInterrupted", err)
	}
	if got := loggedInEmail(t); got != "b@x.com" {
		t.Fatalf("login not restored after interrupt: %s", got)
	}
}

func TestListShowsActiveWithoutQuerying(t *testing.T) {
	app, out := newApp(t, account("personal@x.com", "a"), account("work@x.com", "b"))
	app.QueryUsage = func(context.Context) (map[string]agy.Bucket, error) {
		t.Fatal("agyuse ls must not query quota")
		return nil, nil
	}
	agy.WriteLogin(cred("work@x.com", "b"))

	if err := app.Run([]string{"ls"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out.String(), "\n")
	if lines[0] != "   1  per***@x.com" || lines[1] != "*  2  wor***@x.com" {
		t.Fatalf("unexpected ls output:\n%s", out)
	}
	if strings.Contains(out.String(), "GEMINI") || strings.Contains(out.String(), "Remaining quota") {
		t.Fatalf("ls should not show quota columns or legend:\n%s", out)
	}

	out.Reset()
	agy.WriteLogin(cred("other@x.com", "c"))
	if err := app.Run([]string{"ls"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "oth***@x.com, which is not saved") {
		t.Fatalf("expected unsaved login hint in ls:\n%s", out)
	}
}

func TestShowQueriesOnlyActiveAndUncachedAccounts(t *testing.T) {
	app, _ := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	agy.WriteLogin(cred("a@x.com", "a"))
	cached := testNow.Add(-time.Hour)
	app.Dir.SaveQuota(store.QuotaCache{"b@x.com": {At: cached}})

	if err := app.Run(nil); err != nil {
		t.Fatal(err)
	}
	cache, _ := app.Dir.LoadQuota()
	if !cache["b@x.com"].At.Equal(cached) || !cache["a@x.com"].At.Equal(testNow) {
		t.Fatalf("unexpected cache: %+v", cache)
	}
}

func TestSaveAddsThenUpdates(t *testing.T) {
	app, out := newApp(t)
	agy.WriteLogin(cred("a@x.com", "1"))
	if err := app.Run([]string{"save"}); err != nil {
		t.Fatal(err)
	}
	agy.WriteLogin(cred("a@x.com", "2"))
	if err := app.Run([]string{"save"}); err != nil {
		t.Fatal(err)
	}
	if saved := savedAccounts(t, app); len(saved) != 1 || !strings.Contains(string(saved[0].Credential), `"2"`) {
		t.Fatalf("unexpected accounts: %+v", saved)
	}
	if !strings.Contains(out.String(), "Saved a***@x.com as #1") || !strings.Contains(out.String(), "Updated #1") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestImportCCSwitchKeepsFileOrder(t *testing.T) {
	app, _ := newApp(t, account("m@x.com", "old"))
	file := `{"version":1,"accounts":{
		"3":{"email":"z@x.com","credential":` + string(cred("z@x.com", "z")) + `},
		"1":{"email":"m@x.com","credential":` + string(cred("m@x.com", "new")) + `},
		"2":{"email":"a@x.com","credential":` + string(cred("a@x.com", "a")) + `}}}`
	os.WriteFile(app.CCSwitchFile, []byte(file), 0o600)

	if err := app.Run([]string{"import", "ccswitch"}); err != nil {
		t.Fatal(err)
	}
	saved := savedAccounts(t, app)
	var emails []string
	for _, acc := range saved {
		emails = append(emails, acc.Email)
	}
	if strings.Join(emails, ",") != "m@x.com,z@x.com,a@x.com" {
		t.Fatalf("unexpected order: %v", emails)
	}
	if !strings.Contains(string(saved[0].Credential), "new") {
		t.Fatal("existing account was not updated")
	}
}

func TestLanguageFollowsSystemUntilSet(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	app.SystemLocale = func() string { return "zh-CN" }
	agy.WriteLogin(cred("a@x.com", "a"))

	if err := app.Run([]string{"2"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "agy 已切换到 b***@x.com") {
		t.Fatalf("expected Chinese output from the system language: %s", out)
	}
	out.Reset()
	if err := app.Run([]string{"lang", "en"}); err != nil {
		t.Fatal(err)
	}
	if err := app.Run([]string{"1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "agy now uses a***@x.com") {
		t.Fatalf("lang en was not kept: %s", out)
	}
	out.Reset()
	if err := app.Run([]string{"lang", "auto"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "语言已改为跟随系统") {
		t.Fatalf("lang auto did not return to the system language: %s", out)
	}
}

func TestChineseTableColumnsAlign(t *testing.T) {
	app, out := newApp(t, account("a@x.com", "a"), account("b@x.com", "b"))
	app.SystemLocale = func() string { return "zh_CN.UTF-8" }
	agy.WriteLogin(cred("a@x.com", "a"))
	app.Dir.SaveQuota(store.QuotaCache{"b@x.com": {At: testNow.Add(-3 * time.Minute)}})

	if err := app.Run(nil); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out.String(), "\n")
	col := func(line, text string) int { return displayWidth(line[:strings.Index(line, text)]) }
	if col(lines[0], "更新") != col(lines[1], "刚刚") || col(lines[0], "更新") != col(lines[2], "3 分钟前") {
		t.Fatalf("UPDATED column is misaligned:\n%s", out)
	}
}

func TestQuotaCell(t *testing.T) {
	cases := []struct {
		b    agy.Bucket
		want string
	}{
		{agy.Bucket{RemainingFraction: 0.659, ResetTime: testNow.Add(4*time.Hour + 41*time.Minute + 30*time.Second)}, "65% 4h42m"},
		{agy.Bucket{RemainingFraction: 0.3, ResetTime: testNow.Add(6*24*time.Hour + 3*time.Hour)}, "30% 6d3h"},
		{agy.Bucket{RemainingFraction: 0.1, ResetTime: testNow.Add(10 * time.Second)}, "10% 1m"},
		{agy.Bucket{RemainingFraction: 0.2, ResetTime: testNow.Add(-time.Minute)}, "100%"},
		{agy.Bucket{RemainingFraction: 1, ResetTime: testNow.Add(time.Hour)}, "100%"},
	}
	for _, c := range cases {
		if got, _ := quotaCell(c.b, testNow); got != c.want {
			t.Errorf("quotaCell(%+v) = %q, want %q", c.b, got, c.want)
		}
	}
}
