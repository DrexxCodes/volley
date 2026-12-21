# Changelog

All notable changes to Volley are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [0.1.0] - 2026-12-21

First release.

### Added
- Desktop app built with Wails v2: React 19 UI, Go engine, one small native binary.
- Request builder: all common methods, query params with two-way URL sync, headers with autocomplete, and JSON, text, XML, HTML, form, multipart, binary and GraphQL bodies.
- Response viewer: status, size and time, pretty and searchable JSON, raw and preview modes, headers, cookies, TLS and redirect details.
- Latency breakdown per request: DNS, TCP, TLS, send, wait and download.
- Auth: inherit, Bearer, Basic, API key and OAuth 2.0 (client credentials, password, authorization code with PKCE, refresh).
- File-based, git-friendly collections with folders, inherited headers, variables and auth.
- Environments with secret variables kept out of the shareable files, plus globals and dynamic variables.
- Assertions, value extraction and JavaScript pre-request and post-response scripts (goja).
- Collection runner with iterations, delay and stop on failure.
- Load tester with percentiles, RPS, status histogram and per-second chart.
- Importers for cURL, Postman, Insomnia v4 and OpenAPI/Swagger (JSON and YAML); export to Volley and Postman formats.
- Code snippets for cURL, JavaScript fetch, Node axios, Python requests, Go and PHP.
- WebSocket and Server-Sent Events clients.
- Local mock server with route params, wildcards, delays, CORS and templated bodies.
- Settings for timeouts, redirects, proxy, custom CA and client certificates, TLS verification and cookie jar.
- Light and dark themes, resizable layout, request tabs and history.
- Volley logo and brand assets; footer reads "Developed by Drexx Technologies".
- Go tests for every backend package (run with the race detector) and a Node test for the script prelude.
