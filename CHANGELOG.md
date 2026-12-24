# Changelog

All notable changes to Volley are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [0.3.1] - 2026-12-23

### updt
- Update checks and project links point to the repository's new home at [Drexx-labs/volley](https://github.com/Drexx-labs/volley) ([updater.go](https://github.com/Drexx-labs/volley/blob/main/backend/updater/updater.go))
- The Code button shows a single icon instead of two ([RequestEditor.tsx](https://github.com/Drexx-labs/volley/blob/main/frontend/src/components/request/RequestEditor.tsx))

### fix
- Checking for updates said no release was found after the repository moved ([updater.go](https://github.com/Drexx-labs/volley/blob/main/backend/updater/updater.go))
- Opening the Response tab of a pending request in the port mirror blanked the screen ([MirrorModal.tsx](https://github.com/Drexx-labs/volley/blob/main/frontend/src/components/modals/MirrorModal.tsx))


## [0.3.0] - 2026-12-23

### feat

- Remote server: a public URL for your local server with an auto generated or chosen name, API key, IP allowlist, allowed methods, CORS, extra headers, user agent and timeout, with a live traffic log ([backend/tunnel/](https://github.com/DrexxCodes/volley/tree/main/backend/tunnel), [frontend/src/components/remote/](https://github.com/DrexxCodes/volley/tree/main/frontend/src/components/remote))
- Run from regions: timed requests (DNS, connect, TLS, first byte, total) from regional workers ([cloud/relay/worker/](https://github.com/DrexxCodes/volley/tree/main/cloud/relay/worker))
- Three pricing tiers (Free, Pro, Scale) whose limits the super admin can edit ([backend/cloud/plan/](https://github.com/DrexxCodes/volley/tree/main/backend/cloud/plan), [cloud/supabase/](https://github.com/DrexxCodes/volley/tree/main/cloud/supabase))
- Account link by device code and optional cloud sync of history and remote runs, with credentials removed before upload ([backend/cloud/](https://github.com/DrexxCodes/volley/tree/main/backend/cloud), [backend/api/sync.go](https://github.com/DrexxCodes/volley/blob/main/backend/api/sync.go))
- Cloud website with sign up, pricing, device approval, user dashboard, Paystack billing and a super admin area for plans, users, tunnels, regions and the audit log ([cloud/web/](https://github.com/DrexxCodes/volley/tree/main/cloud/web))
- Development regions and a local relay for testing workers (`make dev-relay`) ([cloud/relay/](https://github.com/DrexxCodes/volley/tree/main/cloud/relay))


- Port mirror: watch a port on your machine without changing your app, and see each request and response with method, headers, body, query and timing ([backend/mirror/](https://github.com/DrexxCodes/volley/tree/main/backend/mirror), [MirrorModal.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/MirrorModal.tsx))
- Forward mode for the port mirror, to record requests to a machine on your LAN or from other devices ([mirror.go](https://github.com/DrexxCodes/volley/blob/main/backend/mirror/mirror.go))
- Replay a captured request as it was, or edit its method, path, headers and body first ([mirror.go](https://github.com/DrexxCodes/volley/blob/main/backend/mirror/mirror.go), [mirror.go](https://github.com/DrexxCodes/volley/blob/main/backend/api/mirror.go))
- Load test builder: multi-step flows where one full pass counts as one, with params, headers, body, auth and value extraction per step, and passes per virtual user with fresh cookies ([LoadTestModal.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadTestModal.tsx), [LoadStepEditor.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadStepEditor.tsx), [flow.go](https://github.com/DrexxCodes/volley/blob/main/backend/loadtest/flow.go), [flow.go](https://github.com/DrexxCodes/volley/blob/main/backend/api/flow.go))
- TypeScript scripts before and after each load test request. Types are stripped, not checked ([loadScript.ts](https://github.com/DrexxCodes/volley/blob/main/frontend/src/utils/loadScript.ts))
- Live feed of load test requests with bodies, errors and script logs, and a summary for each step ([LoadOutcomes.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadOutcomes.tsx))
- Import a load test flow from pasted or dropped JSON, and export it ([flowFile.ts](https://github.com/DrexxCodes/volley/blob/main/frontend/src/utils/flowFile.ts))
- TypeScript colouring in script editors as you type ([CodeArea.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/common/CodeArea.tsx), [highlight.ts](https://github.com/DrexxCodes/volley/blob/main/frontend/src/utils/highlight.ts))

### updt
- History can be listed since a time and merged from the cloud ([backend/history/history.go](https://github.com/DrexxCodes/volley/blob/main/backend/history/history.go))
- Remote button with a live status dot in the top bar ([frontend/src/components/layout/TopBar.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/layout/TopBar.tsx))
- Makefile targets `test-cloud`, `dev-relay` and `dev-web`,  blueprint
- Load test results use labelled charts for throughput, time per pass and failures, with a plain summary and hover details ([LoadChart.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadChart.tsx))
- A load test can start from a typed URL, without a saved request ([LoadStepEditor.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadStepEditor.tsx))
- Load test scripts, assertions and extracted values now run; variables they set last for one pass and are not saved ([flow.go](https://github.com/DrexxCodes/volley/blob/main/backend/api/flow.go))
- The port mirror panels can be resized by dragging ([MirrorModal.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/MirrorModal.tsx))
- Mirror button with a live status dot in the top bar ([TopBar.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/layout/TopBar.tsx))
- The Windows setup offers the official Npcap download when Npcap is missing. Watching a port needs it ([volley.iss](https://github.com/DrexxCodes/volley/blob/main/installer/volley.iss))

### chore
- Added `sucrase` to strip TypeScript types ([package.json](https://github.com/DrexxCodes/volley/blob/main/frontend/package.json))
- Tests for the port mirror and multi-step load tests ([mirror_test.go](https://github.com/DrexxCodes/volley/blob/main/backend/mirror/mirror_test.go), [watch_test.go](https://github.com/DrexxCodes/volley/blob/main/backend/mirror/watch_test.go), [flow_test.go](https://github.com/DrexxCodes/volley/blob/main/backend/api/flow_test.go))

### remov
- The single-request picker in the load test window, replaced by the step builder. Saved requests can still be added as steps ([LoadTestModal.tsx](https://github.com/DrexxCodes/volley/blob/main/frontend/src/components/modals/LoadTestModal.tsx))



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