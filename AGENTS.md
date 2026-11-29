# agyuse Agent Instructions

## Project intent

agyuse switches the Antigravity CLI (`agy`) and the Antigravity desktop app between a
user's saved Google accounts and shows each account's remaining quota in one table.

It only acts when the user runs a command. Do not add automatic account rotation,
background daemons, scheduling, or anything that switches accounts on quota exhaustion:
the README positions agyuse as a manager for the user's own accounts within the Google
Antigravity terms of service, and the code must match that.

agyuse makes no network requests of its own. Quota comes from running the local
`agy --print /usage --output-format json`; never call Google APIs directly or imitate
agy's requests.

Build, test, manual-test and release commands for humans are in
[CONTRIBUTING.md](CONTRIBUTING.md); keep them in sync with the rules below.

## Layout

```text
main.go                 entry point: wires the real dependencies into cli.App
internal/cli            command parsing, the commands, quota table, language setting, terminal colors
internal/agy            agy's login in the system keyring, credential parsing, /usage query
internal/store          files in ~/.agyuse (accounts, quota cache, config) and the CC Switch import format
internal/i18n           English/Chinese text selection and system language detection
npm/agyuse.js           launcher of the npm main package; runs the binary from the platform package
scripts/release         builds release archives and npm packages into dist/
docs/index.html         the project website, served by GitHub Pages from /docs on main
.github/workflows/ci.yml  vet, test and build on Linux, macOS and Windows
```

Dependencies point one way: `cli` may use `store`, `agy` and `i18n`; `store` may use
`agy` and `i18n`; `agy` uses only `i18n`; `i18n` uses no internal package. Only
`main.go` wires real dependencies. Keep each behavior in the package that owns it
instead of adding generic helper packages.

## Facts the code relies on

- agy and the desktop app share one login: the go-keyring entry with service `gemini`
  and user `antigravity` (macOS Keychain, Windows Credential Manager as
  `gemini:antigravity`, Linux Secret Service). agy uses the same go-keyring library, so
  values written through it are read back by agy on every platform.
- The credential is an opaque JSON blob. Store and restore it verbatim; only read the
  email (`id_token_email` or the `id_token` claims) and never print it.
- Running agy sessions and the desktop app keep the old login until restarted.
- agy can only report the logged-in account's quota. An unused account's quota only
  recovers, so cached values of inactive accounts stay meaningful, and a bucket past its
  reset time is shown as full.
- `/usage` output does not name the account, and other programs (CC Switch, the
  desktop app, agy sessions) may rewrite the login while agyuse queries. A quota result
  only counts if the login still belongs to the queried account afterwards.
- `agy --print /usage` falls back to interactive OAuth whenever silent auth fails
  (including transient network errors during token refresh), launching the browser and
  waiting 60s. agyuse runs `agy` with `SSH_CONNECTION=1`, detached from the controlling
  terminal, and cancels it as soon as stderr prints an auth prompt (on macOS this relies
  on `agy` 1.5.16+, which still reads the unlocked Keychain over SSH).
- On Linux without D-Bus, agy keeps its login in an undocumented encrypted file;
  agyuse does not support that environment.

## Invariants

- Any temporary login change (`agyuse -r`) restores the original login afterwards,
  including on errors and on SIGINT/SIGTERM, and restores a logged-out state as logged
  out.
- Before switching away, save agy's current credential for the account being left,
  because agy may have refreshed its tokens.
- Switching to the account that is already active must not touch the login.
- `~/.agyuse` is mode 0700 and `accounts.json` is written atomically with mode 0600. It
  holds refresh tokens in plain text by the developer's decision; do not move secrets
  elsewhere or add encryption without a task that asks for it.
- Output masks emails (`abc***@gmail.com`) and never shows tokens.

## User-facing text

- Every message, error, table header and help text goes through `i18n.T(en, zh)` with
  both languages. Sentinel errors use `*i18n.Error` so they translate when printed.
- The language comes from `agyuse lang` (stored in `config.json`) or else the system
  locale. Table columns are padded with `displayWidth` so Chinese text aligns.
- Every successful command except `-h`, `-v` and `lang` ends with the one-line usage
  hint.
- `README.md` (Chinese, primary) and `README.en.md`, and `CONTRIBUTING.md` and
  `CONTRIBUTING.en.md`, describe the same things. When a command or behavior changes,
  update the documents in both languages, both usage texts in `internal/cli/app.go`,
  and both languages of `docs/index.html` together. The website is one
  self-contained file; do not add external fonts, scripts or build steps.

## Code style

- Go 1.22 is the minimum (`go.mod`); the Linux D-Bus dependency needs at least 1.20.
- Prefer the standard library. Add a dependency only when a small standard-library
  implementation is not reasonable.
- Run `gofmt`. Comments explain why, not what.
- Do not add speculative features, configuration or compatibility layers. Delete
  superseded code instead of keeping old copies.

## Testing

- Tests live next to the code as `*_test.go`, one file per package.
- Never touch the real keyring or `~/.agyuse` in tests: call `keyring.MockInit()` and
  build `cli.App` with a temporary `Dir` and fake `QueryUsage`, `SystemLocale` and `Now`
  (see `newApp` in `internal/cli/cli_test.go`).
- Test behavior whose failure would lose a login or mislead the user: login restore,
  token sync on switch, account selection, import order, file permissions, quota
  display rules, language selection. Do not add tests for trivial code.
- Before finishing a change, run:

  ```sh
  gofmt -l .
  go vet ./...
  GOOS=linux go vet ./...
  GOOS=windows go vet ./...
  go test ./...
  ```

## Checks against the real environment

Only the developer's machine has real accounts. When a real check is needed:

- Note which account is active first (`agyuse`), and leave that account active at the
  end. Do not switch accounts the developer may be using without saying so.
- Avoid `agyuse -r` unless the check needs it; it changes the login while each account
  is queried, which takes a few seconds per account depending on the network.
- Never print credentials or full emails in logs or reports.
- macOS is verified. Windows and Linux are not verified on real machines; do not claim
  they work beyond what CI shows.

## Release

`go run ./scripts/release -version X.Y.Z` builds every platform from a clean commit into
`dist/`: archives and `checksums.txt` for a GitHub Release in `dist/release/`, and npm
packages in `dist/npm/` (platform packages plus the `agyuse` main package, all from the
same binaries). `-allow-dirty` is for rehearsals only. Windows arm64 has no npm package
until npm allows the name `agyuse-win32-arm64`, which its spam detection blocked; then
set its `npm` field in `targets` to true and update the READMEs and CONTRIBUTING.

- Publishing to npm, pushing commits or tags, and creating a GitHub Release are
  separate external actions; each needs the developer's explicit authorization. The
  developer publishes to npm and creates GitHub Releases themselves.
- Publish the platform packages before the main package.
- After a successful publish, tag the exact commit as `vX.Y.Z`. Never reuse, move or
  overwrite a published version or tag.
- Do not commit `dist/` or built binaries.
