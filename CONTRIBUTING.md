# Contributing to Volley

## Setup
You need Go (version in `go.mod`), Node 22 and the Wails CLI:

    go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
    cd frontend && npm install && cd ..
    make dev

## Before opening a pull request
Run `make fmt`, `make typecheck` and `make test`.

- Open an issue first for large changes.
- Keep each pull request to one change and describe how you tested it.
- Never commit tokens, keys or real request history.

Contributions are licensed under the project's MIT License.

## Changelog
Add your change to `CHANGELOG.md` under one of these groups, with pointers to the files or docs:
`feat` (new), `chore` (tooling and upkeep), `fix` (bugs), `updt` (changes to existing behaviour), `remov` (removals).

## Releasing (maintainers)
First add a `## [version] - date` section to `CHANGELOG.md`; the release uses it as its notes.

    git tag v0.2.0
    git push origin v0.2.0
