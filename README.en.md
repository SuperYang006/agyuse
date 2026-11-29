# agyuse

[中文](README.md) · [Website](https://superyang006.github.io/agyuse/)

Switch the Antigravity CLI (`agy`) and the Antigravity desktop app between your Google accounts and see the remaining quota of each one in a single table.

```
$ agyuse
   #  ACCOUNT           GEMINI 5H  GEMINI WEEK  CLAUDE/GPT 5H  CLAUDE/GPT WEEK  UPDATED
   1  per***@gmail.com  100%       100%         100%           100%             2h ago
*  2  wor***@gmail.com  47% 3h47m  65% 6d13h    100%           100%             just now
Remaining quota, then the time until it fully resets.

$ agyuse 1
agy now uses per***@gmail.com (restart running agy sessions and the Antigravity app)
```

agyuse is meant for switching between your own Google accounts, such as a personal and a work account. It is not affiliated with Google; follow the Google Antigravity terms of service. agyuse only switches when you run it and never rotates accounts automatically.

## Install

**npm (recommended)**, requires Node.js 16 or later:

```sh
npm install -g agyuse
```

Or run it without installing: `npx agyuse`. npm downloads only the binary for your platform. Windows arm64 is not on npm yet; download it instead.

**Download**: get the archive for your platform from [GitHub Releases](https://github.com/SuperYang006/agyuse/releases) and put `agyuse` in a directory on your `PATH`.

**From source**, requires Go 1.22 or later:

```sh
go install github.com/SuperYang006/agyuse@latest
```

### Upgrade

agyuse does not update itself; upgrade it the way you installed it. `agyuse -v` shows the current version. Saved accounts live in `~/.agyuse` and are kept across upgrades.

| Installed with | Upgrade |
|---|---|
| npm | `npm install -g agyuse@latest` |
| npx | Run `npx agyuse@latest`; plain `npx agyuse` may keep using an older cached version |
| Download | Download the new version from GitHub Releases and replace the old `agyuse` |
| From source | Run `go install github.com/SuperYang006/agyuse@latest` again |

## Usage

```
agyuse                    list saved accounts with their quota: the active one (marked *)
                          queried live, the others from cache
agyuse ls                 list saved accounts and the active one (*) without querying quota
agyuse -r                 also re-query the inactive accounts one by one (slower)
agyuse <n|text|next>      switch to account n, the account whose email contains text,
                          or the account after the active one
agyuse save               save the account agy is currently logged in with
agyuse rm <n|text>        forget a saved account
agyuse import ccswitch    import the Antigravity accounts saved in CC Switch
agyuse lang [en|zh|auto]  show or set the output language
agyuse -v                 print the version
```

To add accounts, log in with `agy` and run `agyuse save`; log out in `agy` (`/logout`), log in with another account, and run `agyuse save` again. From then on `agyuse <n>` switches without logging in again.

Output follows the system language; `agyuse lang zh` or `agyuse lang en` fixes it and `agyuse lang auto` follows the system again.

The CLI and the desktop app share one login, so a switch applies to both. After a switch, new `agy` sessions use the new account; restart running `agy` sessions and the desktop app.

## How quota is queried

Quota comes from agy's own `/usage` command, which spends no quota. agy can only report the logged-in account, so:

- The active account is queried live on every run, which waits for `agy` and depends on your network.
- Other accounts show their last queried values. An unused account's quota only recovers, and a bucket past its reset time is shown as 100%. The UPDATED column shows how old each value is.
- `agyuse -r` logs agy into each other account in turn and restores the original login afterwards, also on Ctrl-C. `agy` sessions or the desktop app started during the query may pick up the account being queried.
- `/usage` does not say whose quota it reports, so agyuse can only check after each query that the login still belongs to that account. Programs that query quota or switch the `agy` login on their own, such as CC Switch, may change the login during a query. When agyuse notices, the account shows "login changed by another program" and no quota is recorded; if the login is changed and changed back during the query, it goes unnoticed and the quota may be recorded for the wrong account. Pause their automatic quota queries before running `agyuse -r`.

## How it works and what is stored

agy and the desktop app keep their login in the system credential store (macOS Keychain, Windows Credential Manager, Linux Secret Service) under service `gemini`, user `antigravity`. Switching replaces that entry with the saved credential of the chosen account.

agyuse keeps its data in `~/.agyuse/`:

| File | Content |
|---|---|
| `accounts.json` | Email and agy credential (including the refresh token) of each account, in **plain text**, readable only by you (mode 0600) |
| `quota.json` | Quota cache |
| `config.json` | Settings; currently only the language set with `agyuse lang` |

Anyone holding `accounts.json` can use these accounts; do not sync it to cloud storage or a dotfiles repository, or share it. agyuse makes no network requests itself; it only runs the local `agy`.

## Platform support

| Platform | Status |
|---|---|
| macOS | Verified |
| Windows | Implemented, not yet verified on a real machine; feedback welcome |
| Linux desktop with GNOME Keyring or KWallet | Implemented, not yet verified on a real machine; feedback welcome |
| Linux without D-Bus (servers, containers) | Not supported: agy then keeps its login in an undocumented encrypted file |

## Contributing

See [CONTRIBUTING.en.md](CONTRIBUTING.en.md) for building, testing and releasing.

## License

[MIT](LICENSE)
