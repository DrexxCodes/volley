# executor

Turns a request into a sent request and a processed response.

`Prepare` resolves everything: layered variables (globals, collection and folder variables, active environment, runtime overrides), inherited headers, effective auth, the body and the pre-request script. `Run` then sends it with `httpengine` and post-processes the response: assertions, value extraction and the post-response script.

- `types.go` input, script interfaces (`Scripter`) and result types.
- `prepare.go` variable layering, header merging, auth, URL cleanup.
- `body.go` body builders (raw, form, multipart, binary, GraphQL).
- `run.go` send and post-processing.

The JavaScript engine is injected through the `Scripter` interface, so this package has no third party dependencies and is fully testable (`executor_test.go`).
