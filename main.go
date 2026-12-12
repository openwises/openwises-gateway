// openwises-gateway — one place to pick every agent's model. The commands live in
// internal/cli; this is only where the binary starts.
package main

import (
	"github.com/openwises/openwises-gateway/internal/cli"
	// the built-in plugins, registered with the runtime (internal/pluginrt)
	_ "github.com/openwises/openwises-gateway/plugins/all"
)

// version is set at build time: -ldflags "-X main.version=…" (Makefile,
// Dockerfile, openwises-gateway-releases), so it stays in package main.
var version = "dev"

func main() { cli.Main(version) }
