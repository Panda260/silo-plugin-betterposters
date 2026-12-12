package main

import (
	"encoding/json"
	"testing"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
)

func TestManifestLoads(t *testing.T) {
	m, err := manifest.LoadWithChecksum(manifestJSON, "0.0.0-test")
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	caps := m.GetCapabilities()
	if len(caps) != 1 || caps[0].GetType() != "metadata_provider.v1" {
		t.Fatalf("capabilities = %v", caps)
	}
	md := caps[0].GetMetadata().AsMap()
	if md["lookup_images"] != true {
		t.Fatalf("lookup_images not declared")
	}

	schema := m.GetGlobalConfigSchema()
	if len(schema) != 1 {
		t.Fatalf("global config schema = %v", schema)
	}
	var js map[string]any
	if err := json.Unmarshal([]byte(schema[0].GetJsonSchema()), &js); err != nil {
		t.Fatalf("json_schema: %v", err)
	}
}
