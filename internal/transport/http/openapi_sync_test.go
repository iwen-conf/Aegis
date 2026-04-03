package http

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedOpenAPISpecMatchesRootSpec(t *testing.T) {
	embedded, err := openAPIFS.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatalf("failed to read embedded openapi spec: %v", err)
	}

	rootPath := filepath.Join("..", "..", "..", "openapi", "openapi.yaml")
	rootSpec, err := os.ReadFile(rootPath)
	if err != nil {
		t.Fatalf("failed to read root openapi spec: %v", err)
	}

	if !bytes.Equal(embedded, rootSpec) {
		t.Fatalf("embedded openapi spec is out of sync with %s", rootPath)
	}
}
