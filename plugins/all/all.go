// Package all registers every built-in plugin. Only openwises-gateway's main imports
// it: core never imports a plugin, and a plugin never imports another.
package all

import (
	_ "github.com/openwises/openwises-gateway/plugins/budget"
	_ "github.com/openwises/openwises-gateway/plugins/gateway"
	_ "github.com/openwises/openwises-gateway/plugins/groups"
	_ "github.com/openwises/openwises-gateway/plugins/library"
	_ "github.com/openwises/openwises-gateway/plugins/middleware"
	_ "github.com/openwises/openwises-gateway/plugins/otel"
	_ "github.com/openwises/openwises-gateway/plugins/redact"
	_ "github.com/openwises/openwises-gateway/plugins/rotation"
	_ "github.com/openwises/openwises-gateway/plugins/routing"
	_ "github.com/openwises/openwises-gateway/plugins/search"
	_ "github.com/openwises/openwises-gateway/plugins/sessions"
	_ "github.com/openwises/openwises-gateway/plugins/tools"
	_ "github.com/openwises/openwises-gateway/plugins/usage"
	_ "github.com/openwises/openwises-gateway/plugins/warmups"
)
