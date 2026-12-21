# build

Files used when packaging the desktop app with Wails.

- `appicon.png` 1024 px app icon. Wails generates the Windows `.ico` and the macOS icon from it.
- `bin/` build output (created by `wails build`, ignored by git).

Platform specific overrides (`windows/`, `darwin/`) can be added here later, see the Wails docs.
