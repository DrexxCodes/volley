# models

The data types shared by every Volley module: `Request`, `Response`, `Auth`, `Settings`, `Environment`, `Bundle`, run and load test results, mock server types and stream events.

- No logic and no I/O, only types, constants and `Normalize()` helpers that replace nil slices so JSON never carries `null` arrays.
- JSON tags are the contract with the UI. The matching TypeScript types live in `frontend/src/types/models.ts`. Change both together.

Files: `request.go`, `response.go`, `workspace.go` (tree, environments, bundles, history), `settings.go`, `tools.go` (runner, load test, mock, streams, misc).
