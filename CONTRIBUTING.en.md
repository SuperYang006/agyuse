# Contributing

[中文](CONTRIBUTING.md)

The code layout, the behavior that must be preserved and the testing principles are in
[AGENTS.md](AGENTS.md). This file lists the commands used during development.

## Requirements

- Go 1.22 or later
- Node.js 16 or later (only to rehearse npm packaging)
- The Antigravity CLI (`agy`), installed and logged in, for manual testing

## Build and run

```sh
go run . -h                            # run without installing
go build -o ~/.local/bin/agyuse .      # build into a directory on your PATH
```

Run the build command again after changing the code to replace the old binary.

## Automated checks

Run before committing:

```sh
gofmt -l .                # no output means the formatting is correct
go vet ./...
GOOS=linux go vet ./...
GOOS=windows go vet ./...
go test ./...
```

The tests use an in-memory keyring and temporary directories; they do not touch your
agy login or `~/.agyuse`. After a push, GitHub Actions runs the same checks on Linux,
macOS and Windows.

## Manual testing

Manual tests use your real accounts. Run `agyuse` first and note the active account
(the row with `*`); switch back to it when you are done.

```sh
agyuse                # list accounts: the active one queried live, the others from cache
agyuse ls             # list saved accounts and the active one (*) without querying quota
agyuse -r             # re-query every account; each "querying..." row is replaced by its result
agyuse 2              # switch to account 2
agyuse 2              # switch again; it should say nothing needs to change
agyuse next           # switch to the next account
agyuse save           # save the account agy is logged in with
agyuse lang zh        # switch the output to Chinese, then run agyuse
agyuse lang auto      # follow the system language again
agyuse -h             # help
```

Notes:

- `agyuse -r` changes the login while it queries; do not start `agy` or the desktop app
  meanwhile. Press Ctrl-C during a query, then run `agyuse`: the `*` must still be on
  the original account.
- After a switch, restart running `agy` sessions and the desktop app.
- Do not post full emails or the content of `~/.agyuse/accounts.json` in logs,
  screenshots or issues.

## Release

Build from a clean commit (the script refuses uncommitted changes; `-allow-dirty` is for
rehearsals only):

```sh
go run ./scripts/release -version 0.1.0
```

The output is in `dist/`:

- `dist/release/`: archives for every platform and `checksums.txt`, to upload to the
  GitHub Release `v0.1.0`.
- `dist/npm/`: the platform packages and the `agyuse` main package. The script prints
  the publish commands at the end. Publish the platform packages before the main package.
  npm's spam detection blocked the name `agyuse-win32-arm64` and an appeal is pending;
  until it is allowed, Windows arm64 is released only as an archive (see `targets` in
  `scripts/release/main.go`).

Rehearse an npm install in a temporary directory before publishing (macOS arm64 shown):

```sh
T=$(mktemp -d)
(cd dist/npm/agyuse-darwin-arm64 && npm pack --pack-destination "$T")
(cd dist/npm/agyuse && npm pack --pack-destination "$T")
npm install -g --prefix "$T/prefix" "$T"/agyuse-darwin-arm64-0.1.0.tgz "$T"/agyuse-0.1.0.tgz
"$T/prefix/bin/agyuse" -v
rm -rf "$T"
```

After a successful publish, tag the commit the release was built from as `v0.1.0`.
Never reuse or move a published version or tag.

## Documentation

Keep `README.md` (Chinese) and `README.en.md`, and `CONTRIBUTING.md` and
`CONTRIBUTING.en.md`, in sync. When a command or behavior changes, update the documents
in both languages and the English and Chinese help texts in `internal/cli/app.go`.
