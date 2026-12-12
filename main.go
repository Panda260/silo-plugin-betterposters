// Command silo-plugin-betterposters is a Silo plugin that offers styled btttr.cc
// posters for movies and series as an artwork-only metadata provider.
package main

import (
	_ "embed"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/Panda260/silo-plugin-betterposters/internal/provider"
)

var version string

//go:embed manifest.json
var manifestJSON []byte

func main() {
	p := provider.New()
	runtime.ServeManifestWithOptions(manifestJSON, version, runtime.CapabilityServers{
		MetadataProvider: p,
	}, runtime.WithConfigure(p.Configure))
}
