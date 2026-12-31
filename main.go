// Command silo-plugin-metadata-betterposters is a Silo plugin that offers styled btttr.cc
// posters for movies and series as an artwork-only metadata provider.
package main

import (
	"context"
	_ "embed"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/admin"
	"github.com/Panda260/silo-plugin-metadata-betterposters/internal/provider"
)

var version string

//go:embed manifest.json
var manifestJSON []byte

const pluginID = "panda260.betterposters"

func main() {
	p := provider.New()
	page := admin.New(admin.RuntimeHost{PluginID: pluginID}, p)
	runtime.ServeManifestWithOptions(manifestJSON, version, runtime.CapabilityServers{
		MetadataProvider: p,
		HttpRoutes:       page,
	}, runtime.WithConfigure(func(ctx context.Context, entries []*pluginv1.ConfigEntry) error {
		page.Configure(entries)
		return p.Configure(ctx, entries)
	}))
}
