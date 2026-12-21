# interpolate

Expands `{{variable}}` references.

- Variables come from layers, lowest priority first (globals, collection, environment, runtime overrides). Later layers win.
- Values can reference other variables (nesting is capped to avoid loops).
- Unknown names are left as they are and reported through `Missing()`, which the UI shows as a warning.
- Dynamic variables: `{{$guid}}`, `{{$timestamp}}`, `{{$timestampMs}}`, `{{$isoTimestamp}}`, `{{$randomInt}}`, `{{$randomString}}`, `{{$randomEmail}}`, `{{$randomBoolean}}`.
