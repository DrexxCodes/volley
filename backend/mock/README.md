# mock

A small local HTTP mock server for trying clients against fake endpoints.

Routes match by method (or `*`) and path. Paths support `:param` segments and a trailing `*` wildcard, and exact routes beat wildcard ones. A route answers with a status, headers, a body and an optional delay. Bodies and header values can use `{{params.x}}`, `{{query.x}}`, `{{header.x}}`, `{{body}}`, `{{$guid}}`, `{{$timestamp}}` and `{{$randomInt}}`.

The server listens on `127.0.0.1` only. The configuration is saved as `mock.json` in the workspace and every received request is logged and streamed to the UI.
