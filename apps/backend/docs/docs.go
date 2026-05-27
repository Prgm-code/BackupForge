package docs

import _ "embed"

// OpenAPIYAML is the versioned OpenAPI contract served by the API server.
//
//go:embed openapi.yaml
var OpenAPIYAML []byte
