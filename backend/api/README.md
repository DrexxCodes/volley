# api

The single object (`Service`) that Wails binds to the UI. Every exported method becomes `window.go.api.Service.<Method>` in the browser, and `frontend/src/bridge/api.ts` is the typed wrapper around them.

- `service.go` creates the service, opens the workspace, tracks cancellable runs.
- `exec.go` sending requests, snippets, OAuth token fetching, GraphQL introspection.
- `workspace.go` collections, environments and variables.
- `data.go` history, settings, cookies, import and export.
- `runs.go` collection runner, load test, mock server, WebSocket and SSE.

Events pushed to the UI: `runner:progress`, `loadtest:progress`, `mock:log`, `stream:event`.

Keep methods thin. Real work belongs in the focused packages. `api_test.go` drives the service end to end the way the UI does.

## Cloud (0.3.0)

- `cloud.go`: account link, settings, regions, tunnel start/stop/status/rules/logs, remote runs. Events `tunnel:status`, `tunnel:log`, `cloud:linked`.
- `sync.go`: optional sync of history and remote runs, scrubbed of credentials before upload. Event `cloud:synced`.
