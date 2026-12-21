# jsonpath

A deliberately small JSONPath subset used by assertions and value extraction.

Supported: `$`, `.key`, `['key']`, `[0]`, `[-1]`, `.*` and `[*]`, plus a pseudo property `.length` on arrays and strings. Recursive descent (`..`) and filters are not supported and simply do not match.

`Get` returns the value (a list for wildcards), `ToString` renders it the way variables and assertions need it, `TypeName` gives the JSON type.
