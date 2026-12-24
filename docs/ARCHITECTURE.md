# Architecture

Volley has three layers with one narrow seam between each.

```
React UI (frontend/)  <-- window.go.api.Service.* and events -->  Go engine (backend/)
          \                                                           /
           +------------------ Wails shell (main.go) -----------------+
```

## The shell

`main.go` is the only file that imports Wails. It embeds the built UI (`frontend/dist`), opens the window and binds one object, `api.Service`. Two closures connect the backend to Wails: one emits events to the UI, one opens the system browser (OAuth). Nothing else in the backend knows Wails exists, so the engine can be reused from a CLI or a test.

## The seam between UI and engine

- Calls: every exported method of `api.Service` is callable from the UI. `frontend/src/bridge/api.ts` is the only UI module that does this, and it is typed against `frontend/src/types/models.ts`, which mirrors `backend/models`.
- Events (engine to UI): `runner:progress`, `loadtest:progress`, `mock:log`, `stream:event`.
- Cancellation: the UI picks a `runId` and calls `Cancel(runId)`. The same id works for single requests, collection runs and load tests.

When you add an API method: write it on `Service`, add it to `api.ts`, and extend both model files if a new type crosses the seam. A test in `backend/api` shows the pattern.

## The engine

Packages are small and depend downwards only:

```
api -> executor -> httpengine, auth, interpolate, assertions, jsonpath
api -> collections, environments, history, settings, runner, loadtest, mock, protocols, importers, snippets
everything -> models, fsutil
```

The one place where a heavy dependency would leak is scripting. `executor` defines a `Scripter` interface and `main.go` injects the goja based implementation, so the executor and everything above it test without a JavaScript engine.

### Request lifecycle

1. The UI sends the request, the saved path (empty for a draft) and a run id.
2. `api` builds the context: settings, the folder chain of the path, globals and the active environment.
3. `executor.Prepare` runs the pre-request script, expands variables, merges inherited headers, resolves auth (fetching an OAuth token if needed) and builds the body.
4. `httpengine` sends it and records the timing breakdown with `httptrace`.
5. `executor` evaluates assertions, extracts captures and runs the post-response script.
6. `api` saves variables that were set or captured into the active environment (or globals), records the history entry and returns the response.

## The UI

React with a tiny `useSyncExternalStore` based store (no state library). Folders: `store/` for state, `components/` split by area, `hooks/`, `utils/` for pure helpers, `styles/` for CSS variables and themes. The footer text "Developed by Drexx Technologies" lives in `components/layout/Footer.tsx`.

## Volley Cloud (optional)

Volley still works fully offline. When the user links an account (device code approval in the browser, no password in the app) three things become available, each limited by the plan:

1. **Tunnel**: the agent in `backend/tunnel` opens a WebSocket to the relay edge. A public URL `name.<base domain>` is served by sending each request through that socket to the local port.
2. **Remote runs**: the app asks a regional worker to time a request from that region.
3. **Sync**: history and remote results are copied to the account (credentials and scripts removed first) and can be loaded on another computer.

See [CLOUD.md](CLOUD.md) for the components, limits and deployment.
