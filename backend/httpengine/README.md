# httpengine

Sends HTTP requests with Go's `net/http` and reports what happened.

- `engine.go` `Engine.Do` sends a `Spec` and always returns a `models.Response`; failures are reported in `Response.Error` with a readable hint.
- `tracer.go` collects `httptrace` events into the DNS, TCP, TLS, send, wait and download breakdown (summed across redirects).
- `transport.go` TLS (skip verify, custom CA, client certificates), proxy modes and the shared transport.
- `response.go` converts the Go response: headers, cookies, TLS details, text or base64 body, error classification.
- `options.go` merges global settings with per-request overrides.

A load test reuses one engine (and its connection pool) with `DiscardBody` on. Cold-connection timings in the UI come from a fresh engine per request.
