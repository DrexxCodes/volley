# backend

The Go engine of Volley. Each folder is one concern with a small, clear API, and almost everything is plain standard-library Go.

```
models/         Shared data types (request, response, settings, ...). No logic.
api/            The one object bound to the UI. Thin glue over everything below.
executor/       Turns a request into a sent request and a processed response.
httpengine/     net/http client with timing breakdown, TLS, proxy and redirects.
auth/           Bearer, Basic, API key and OAuth 2.0 flows.
interpolate/    {{variable}} expansion with layered sources and dynamic values.
assertions/     Declarative response checks.
jsonpath/       Small JSONPath subset for assertions and captures.
scripting/      JavaScript pre and post scripts (goja).
collections/    File-based collections tree, folders and requests.
environments/   Environments, globals and secret handling.
history/        Capped list of sent requests.
settings/       Global application settings.
runner/         Runs a list of requests in order.
loadtest/       Concurrent load generator.
importers/      cURL, Postman, Insomnia, OpenAPI in; Postman out.
snippets/       Code generation for several languages.
mock/           Local mock HTTP server.
protocols/      WebSocket and Server-Sent Events sessions.
fsutil/         Atomic writes, JSON helpers, slugs, safe path joining.
internal/ids/   Random id helpers.
```

## How a request flows

```
UI -> api.Service.SendRequest
        -> executor.Prepare   (variables, inherited headers and auth, body, pre script)
        -> httpengine.Do      (send, trace timings)
        -> executor.postProcess (assertions, captures, post script)
     <- models.Response
```

## Rules of the house

- `models` imports nothing from the other packages.
- Packages talk through small interfaces (for example `executor.Scripter`), so the JavaScript engine is injected, not imported by the executor.
- Only `main.go` knows about Wails.
- Every package has tests next to it, except `scripting`, which is covered by `prelude.test.mjs` and needs the goja module to build.

Run the Go tests with `make test-go` from the project root.

## Cloud packages (0.3.0)

`cloud/` (account client, sync, plan helpers), `tunnel/` (agent and wire protocol) and `remoteruns/` (saved remote results). All are optional at runtime: with no linked account Volley behaves exactly as before.
