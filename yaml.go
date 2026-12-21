package main

import (
	"encoding/json"

	"gopkg.in/yaml.v3"
)

// yamlToJSON lets the OpenAPI importer read YAML documents. It is wired in
// from main so the importers package itself stays free of third party code.
func yamlToJSON(data []byte) ([]byte, error) {
	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}
