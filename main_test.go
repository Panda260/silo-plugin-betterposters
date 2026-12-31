package main

import (
	"encoding/json"
	"testing"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/admin"
)

func TestManifestLoads(t *testing.T) {
	m, err := manifest.LoadWithChecksum(manifestJSON, "0.0.0-test")
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	caps := m.GetCapabilities()
	if m.GetPluginId() != pluginID {
		t.Fatalf("plugin_id = %q, code says %q", m.GetPluginId(), pluginID)
	}
	if len(caps) != 2 || caps[0].GetType() != "metadata_provider.v1" || caps[0].GetId() != admin.CapabilityID {
		t.Fatalf("capabilities = %v", caps)
	}
	md := caps[0].GetMetadata().AsMap()
	if md["lookup_images"] != true {
		t.Fatalf("lookup_images not declared")
	}

	schema := m.GetGlobalConfigSchema()
	if len(schema) != 2 || schema[1].GetKey() != admin.ConfigKey || !schema[1].GetAdminForm().GetFields()[0].GetSecret() {
		t.Fatalf("global config schema = %v", schema)
	}
	for _, sc := range schema {
		var js map[string]any
		if err := json.Unmarshal([]byte(sc.GetJsonSchema()), &js); err != nil {
			t.Fatalf("json_schema %s: %v", sc.GetKey(), err)
		}
	}
	for _, r := range m.GetHttpRoutes() {
		if r.GetAccess() != "admin" {
			t.Fatalf("route %s is open to %q", r.GetPath(), r.GetAccess())
		}
	}
}
