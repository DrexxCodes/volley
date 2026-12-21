# assertions

Evaluates the declarative checks from a request's Tests tab against a response.

Targets: `status`, `header`, `body`, `json` (via `jsonpath`), `time`, `size`.
Operators: `equals`, `notEquals`, `contains`, `notContains`, `matches` (regex), `exists`, `notExists`, `gt`, `gte`, `lt`, `lte`, `type`.

Each assertion produces a `models.TestResult` with a readable name (for example `json user.name equals Ada`) and, on failure, what was actually found.
