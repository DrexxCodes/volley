# importers

Brings other tools' data into Volley and writes Postman files out.

- `curl.go` cURL commands (bash quoting, `$'...'` strings from browser dev tools, `-F`, `-u`, `-G`, `-k`, `-L` and more).
- `postman.go` Postman collections v2.x and environment files.
- `insomnia.go` Insomnia v4 JSON exports (folders, requests, environments, templates).
- `openapi.go` OpenAPI 3 and Swagger 2: folders by tag, example bodies from schemas, auth scheme mapping.
- `postman_export.go` exports a bundle as a Postman v2.1 collection.
- `importers.go` format detection, the common `Result` type and helpers.

YAML OpenAPI files need a YAML converter. The application wires one in (`importers.YAMLToJSON`, see `yaml.go` at the project root) so this package stays dependency free.

Things that cannot be converted (for example Postman `pm.*` scripts) are reported as warnings instead of being silently dropped.
