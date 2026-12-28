package httpserver

import _ "embed"

// openapiJSON is the canonical OpenAPI 3 document. Keep it in lockstep with
// Handler() routes; docs/agent-guide.md tells bots to diff against this file.
//
//go:embed openapi.json
var openapiJSON []byte
