# Changelog

All notable changes to Volley are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [0.2.1] - 2026-12-21

### fix
- Update checks no longer fail with "403 Forbidden" when GitHub’s API rate limit is used up ([backend/updater/updater.go](https://github.com/DrexxCodes/volley/blob/main/backend/updater/updater.go))

### feat
- A “What’s new” window after installing a new version ([WhatsNewModal.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/WhatsNewModal.tsx))
- View the full changelog on GitHub from Settings → Updates ([UpdatesPanel.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/UpdatesPanel.tsx))

### updt
- The Windows setup file now uses the Volley logo as its icon ([installer/volley.iss](https://github.com/DrexxCodes/volley/blob/main/installer/volley.iss))

## [0.2.0] - 2026-12-21

### feat
- In-app updates from GitHub releases with checksum verification, progress bar and automatic install ([backend/updater/](https://github.com/DrexxCodes/volley/tree/main/backend/updater), [backend/api/update.go](https://github.com/DrexxCodes/volley/blob/main/backend/api/update.go), [frontend/src/components/modals/UpdatesPanel.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/UpdatesPanel.tsx))
- Load testing terms that must be accepted before use ([frontend/src/components/modals/LoadTestAgreement.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadTestAgreement.tsx))

### chore
- Tag-triggered builds and releases for Windows, macOS and Linux ([.github/workflows/release.yml](https://github.com/DrexxCodes/volley/blob/main/.github/workflows/release.yml), [installer/volley.iss](https://github.com/DrexxCodes/volley/blob/main/installer/volley.iss))
- MIT license, security policy and contributing guide ([LICENSE](https://github.com/DrexxCodes/volley/blob/main/LICENSE), [SECURITY.md](https://github.com/DrexxCodes/volley/blob/main/SECURITY.md), [CONTRIBUTING.md](https://github.com/DrexxCodes/volley/blob/main/CONTRIBUTING.md))

### fix
- `*.localhost` hosts now resolve to your machine for HTTP and WebSocket requests ([backend/httpengine/localhost.go](https://github.com/DrexxCodes/volley/blob/main/backend/httpengine/localhost.go), [backend/httpengine/transport.go](https://github.com/DrexxCodes/volley/blob/main/backend/httpengine/transport.go), [backend/protocols/wsclient.go](https://github.com/DrexxCodes/volley/blob/main/backend/protocols/wsclient.go))

### updt
- The app version is set from the release tag ([main.go](https://github.com/DrexxCodes/volley/blob/main/main.go))
- Settings has a new Updates tab ([frontend/src/components/modals/SettingsModal.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/SettingsModal.tsx))
- README links to the project policies ([README.md](https://github.com/DrexxCodes/volley/blob/main/README.md))

### remov
- Nothing removed.

## [0.1.0] - 2026-12-21

First release.

### feat
- Desktop app built with Wails v2: React 19 UI, Go engine, one small native binary. ([main.go](https://github.com/DrexxCodes/volley/blob/main/main.go), [wails.json](https://github.com/DrexxCodes/volley/blob/main/wails.json))
- Request builder: all common methods, query params with two-way URL sync, headers with autocomplete, and JSON, text, XML, HTML, form, multipart, binary and GraphQL bodies. ([frontend/src/components/request/](https://github.com/DrexxCodes/volley/tree/main/frontend/src/components/request))
- Response viewer: status, size and time, pretty and searchable JSON, raw and preview modes, headers, cookies, TLS and redirect details. ([frontend/src/components/response/](https://github.com/DrexxCodes/volley/tree/main/frontend/src/components/response))
- Latency breakdown per request: DNS, TCP, TLS, send, wait and download. ([backend/httpengine/tracer.go](https://github.com/DrexxCodes/volley/blob/main/backend/httpengine/tracer.go))
- Auth: inherit, Bearer, Basic, API key and OAuth 2.0 (client credentials, password, authorization code with PKCE, refresh). ([backend/auth/](https://github.com/DrexxCodes/volley/tree/main/backend/auth))
- File-based, git-friendly collections with folders, inherited headers, variables and auth. ([backend/collections/](https://github.com/DrexxCodes/volley/tree/main/backend/collections), [docs/WORKSPACE-FORMAT.md](https://github.com/DrexxCodes/volley/blob/main/docs/WORKSPACE-FORMAT.md))
- Environments with secret variables kept out of the shareable files, plus globals and dynamic variables. ([backend/environments/](https://github.com/DrexxCodes/volley/tree/main/backend/environments))
- Assertions, value extraction and JavaScript pre-request and post-response scripts (goja). ([backend/assertions/](https://github.com/DrexxCodes/volley/tree/main/backend/assertions), [backend/scripting/](https://github.com/DrexxCodes/volley/tree/main/backend/scripting), [docs/SCRIPTING.md](https://github.com/DrexxCodes/volley/blob/main/docs/SCRIPTING.md))
- Collection runner with iterations, delay and stop on failure. ([backend/runner/](https://github.com/DrexxCodes/volley/tree/main/backend/runner))
- Load tester with percentiles, RPS, status histogram and per-second chart. ([backend/loadtest/](https://github.com/DrexxCodes/volley/tree/main/backend/loadtest))
- Importers for cURL, Postman, Insomnia v4 and OpenAPI/Swagger (JSON and YAML); export to Volley and Postman formats. ([backend/importers/](https://github.com/DrexxCodes/volley/tree/main/backend/importers))
- Code snippets for cURL, JavaScript fetch, Node axios, Python requests, Go and PHP. ([backend/snippets/](https://github.com/DrexxCodes/volley/tree/main/backend/snippets))
- WebSocket and Server-Sent Events clients. ([backend/protocols/](https://github.com/DrexxCodes/volley/tree/main/backend/protocols))
- Local mock server with route params, wildcards, delays, CORS and templated bodies. ([backend/mock/](https://github.com/DrexxCodes/volley/tree/main/backend/mock))
- Settings for timeouts, redirects, proxy, custom CA and client certificates, TLS verification and cookie jar. ([backend/settings/](https://github.com/DrexxCodes/volley/tree/main/backend/settings))
- Light and dark themes, resizable layout, request tabs and history. ([frontend/src/styles/](https://github.com/DrexxCodes/volley/tree/main/frontend/src/styles))
- Volley logo and brand assets; footer reads "Developed by Drexx Technologies". ([assets/brand/](https://github.com/DrexxCodes/volley/tree/main/assets/brand))
- Go tests for every backend package (run with the race detector) and a Node test for the script prelude. ([Makefile](https://github.com/DrexxCodes/volley/blob/main/Makefile))
