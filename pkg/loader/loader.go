package loader

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// LoadSpec loads an OpenAPI spec from a local file path or a URL and
// returns the parsed *openapi3.T. It supports JSON and YAML.
func LoadSpec(source string) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true

	// Determine if source is a URL
	u, err := url.Parse(source)
	if err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		doc, err := loader.LoadFromURI(u)
		if err != nil {
			return nil, fmt.Errorf("failed to load spec from URL %s: %w", source, err)
		}
		return doc, nil
	}

	// Otherwise treat as file path
	// Support file:// prefix
	source = strings.TrimPrefix(source, "file://")

	doc, err := loader.LoadFromFile(source)
	if err != nil {
		return nil, fmt.Errorf("failed to load spec from file %s: %w", source, err)
	}
	return doc, nil
}
