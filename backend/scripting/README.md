# scripting

Runs the JavaScript pre-request and post-response scripts with [goja](https://github.com/dop251/goja), a pure Go engine (no cgo).

- `prelude.js` defines the `volley` and `console` objects in JavaScript (env, request, response, test, expect, crypto helpers). It only needs a handful of native functions.
- `engine.go` registers those natives, runs prelude then user code in a fresh runtime with a 5 second limit, and reads back the changed request, variables, logs and test results. It implements `executor.Scripter`.
- `prelude.test.mjs` tests the prelude with Node: `node --test backend/scripting/prelude.test.mjs`.

The full script API is in [docs/SCRIPTING.md](../../docs/SCRIPTING.md).

This is the only backend package that needs a third party module (goja), so it is built by `make setup` followed by `make build`.
