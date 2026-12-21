<p align="center">
  <img src="assets/brand/volley-logo-light.svg" alt="Volley" width="420" />
</p>

# Volley

A fast, local API testing client. Build a request, send it, and see the response with a full latency breakdown. Think Thunder Client, Bruno, Insomnia and Hoppscotch, but with a Go engine underneath and everything stored as plain files you can commit to git.

- **UI:** React 19 + TypeScript (Vite)
- **Engine:** Go (all networking, storage, importers, runner, mock server)
- **Shell:** Wails v2 desktop app (one small native binary, no Electron)

Developed by Drexx Technologies.

## Features

| Area | What you get |
| --- | --- |
| Requests | Method, URL, query params, headers, bodies (JSON, text, XML, HTML, form, multipart, binary, GraphQL), tabs, history |
| Response | Status, size, total time, pretty JSON with search, raw and preview views, headers, cookies, TLS and redirect details |
| Timing | DNS, TCP, TLS, send, wait (TTFB) and download breakdown from Go's `httptrace` |
| Auth | Inherit, Bearer, Basic, API key, OAuth 2.0 (client credentials, password, authorization code with PKCE, refresh) |
| Organisation | Collections and folders on disk, inherited headers, variables and auth, environments with secrets, globals |
| Variables | `{{name}}` everywhere, plus dynamic ones such as `{{$guid}}` and `{{$timestamp}}` |
| Tests | Assertion builder, value extraction into variables, JavaScript pre-request and post-response scripts |
| Runner | Run a collection or folder in order, several iterations, stop on failure, live results |
| Load test | Concurrency, duration or request count, RPS, p50 to p99 percentiles, status histogram |
| Import and export | cURL, Postman (collection and environment), Insomnia v4, OpenAPI 3 and Swagger 2 (JSON and YAML), Volley; export to Volley and Postman |
| Code snippets | cURL, JavaScript fetch, Node axios, Python requests, Go net/http, PHP cURL |
| Protocols | GraphQL (with schema introspection), WebSocket, Server-Sent Events |
| Mock server | Local routes with `:params`, wildcards, delays, CORS and templated bodies |
| Settings | Timeouts, redirects, proxy, custom CA and client certificates, skip TLS verification, cookie jar, light and dark themes |

## Quick start

You need Go 1.24+, Node 20+ and the Wails CLI:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor          # checks platform prerequisites (WebView2, GTK, Xcode tools)
```

Then, from this folder:

```bash
make setup            # fetches Go and npm dependencies
make dev              # live development window
make build            # production binary in build/bin
```

No `make`? The same steps by hand:

```bash
go get github.com/wailsapp/wails/v2@latest github.com/dop251/goja@latest gopkg.in/yaml.v3@latest
go mod tidy
cd frontend && npm install && cd ..
wails dev
```

## Project layout

```
volley/
  main.go, yaml.go    Wails entry point (the only place that touches Wails)
  wails.json          Wails project config
  Makefile            setup, dev, build, test shortcuts
  backend/            Go engine, one folder per concern (see backend/README.md)
  frontend/           React UI (see frontend/README.md)
  assets/             Logo and brand files
  build/              App icon and build output
  docs/               Architecture, scripting and file format notes
  CHANGELOG.md        What changed in each version
```

Every folder has its own README that explains what lives there.

## Where your data lives

Collections, environments and the mock config are plain JSON in a workspace folder (default `~/Volley`, change it in Settings). Settings and history live in the OS config folder. See [docs/WORKSPACE-FORMAT.md](docs/WORKSPACE-FORMAT.md).

Secret environment variables are stored in `*.secrets.local.json` files that the workspace `.gitignore` excludes, so the rest of the workspace is safe to commit.

## Keyboard shortcuts

| Shortcut | Action |
| --- | --- |
| Ctrl/Cmd + Enter | Send request |
| Ctrl/Cmd + S | Save request |
| Ctrl/Cmd + T | New tab |
| Ctrl/Cmd + W | Close tab |
| Ctrl + Tab, Ctrl/Cmd + Shift + [ and ] | Switch tabs |
| Esc | Close dialog |

## Testing

```bash
make test-go          # Go tests with the race detector
make test-js          # script prelude tests (Node)
make typecheck        # strict TypeScript check of the UI
```

## Known limitations (v0.1.0)

- Pre-request scripts see the request before `{{variables}}` are expanded.
- `volley.env.unset()` removes a variable for the current request only, it does not delete it from the stored environment.
- The load tester resolves dynamic variables such as `{{$guid}}` once, before it starts.
- WebSocket connections do not use the proxy setting yet.
- Request history stores the requests you sent, including any tokens in them. It lives in your OS config folder, not in the workspace.

## License and credits

Developed by Drexx Technologies.

Released under the [MIT License](LICENSE). See [CONTRIBUTING](CONTRIBUTING.md) and [SECURITY](SECURITY.md).
