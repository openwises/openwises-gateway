package gateway

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/openwises/openwises-gateway/internal/catalog"
	"github.com/openwises/openwises-gateway/internal/provider"
)

// A Remote openwises-gateway searches the web for the models it serves as it would
// for its own agents: by the model's provider, when that searches by
// itself, else with its own searcher. Its list says which of the two for
// each model (web_search: "native" or "openwises-gateway"), and a web search offered
// to one of them goes to it as it was offered rather than being run here
// with this openwises-gateway's searcher (Player on Discord: remoteOwgw/glm-5.3's
// searches went to another model). Only a model it searches by itself,
// natively, is one this openwises-gateway may search with for its other models: a
// search openwises-gateway runs for another model is marked (SearchingHeader), and
// the other openwises-gateway runs no searcher of its own for it, so two owgws
// that each name the other never ask each other in turn.

// SearchingHeader marks a request a openwises-gateway made to search for another
// model, to a remote openwises-gateway, which then searches only by the model itself.
const SearchingHeader = "X-Openwises-Gateway-Searching"

// Web search as a Remote openwises-gateway's list says it.
const (
	searchNative = "native"
	searchOwgw   = "openwises-gateway"
)

// remoteSearch is how a Remote openwises-gateway says it searches the web for model,
// "" for another provider or a model it doesn't.
func remoteSearch(p provider.Provider, model string) string {
	if !p.IsRemoteOwgw() {
		return ""
	}
	if i := slices.IndexFunc(p.Available(), func(m catalog.Model) bool { return m.ID == model }); i >= 0 {
		return p.Available()[i].WebSearch
	}
	return ""
}

// remoteSearchesAny is whether a Remote openwises-gateway searches natively for any
// of its models, which makes it one this openwises-gateway may search with.
func remoteSearchesAny(p provider.Provider) bool {
	return p.IsRemoteOwgw() && slices.ContainsFunc(p.Available(), func(m catalog.Model) bool { return m.WebSearch == searchNative })
}

// searchableModel is a model of p that openwises-gateway may search with: a Gemini
// on a Google sign-in, one a Remote openwises-gateway searches natively for, any
// other provider's.
func searchableModel(p provider.Provider, model string) bool {
	switch {
	case googleAccount(p):
		return searchModel(model)
	case p.IsRemoteOwgw():
		return remoteSearch(p, model) == searchNative
	}
	return true
}

// webSearchOf is what this openwises-gateway's list tells another openwises-gateway of how it
// searches for e (remoteSearch): openwises-gateway is whether it has a searcher.
func webSearchOf(e provider.Entry, owgw bool) string {
	p := e.Provider
	if e.Group == "" {
		if p.IsRemoteOwgw() && remoteSearch(p, e.Model) == searchNative || codeAssistSearches(p, provider.CodeAssist, e.Model) {
			return searchNative
		}
		for _, proto := range p.Speaks() {
			if searchesItself(p, proto) || modelSearches(p, proto, e.Model) {
				return searchNative
			}
		}
	}
	if owgw || searchesOwn(p) {
		return searchOwgw
	}
	return ""
}

// markSearching marks a request to a remote openwises-gateway made for a search.
func markSearching(ctx context.Context, req *http.Request) {
	if searching(ctx) {
		req.Header.Set(SearchingHeader, "1")
	}
}

// searchingFrom is whether a request is a search another openwises-gateway made.
func searchingFrom(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("User-Agent"), "openwises-gateway/") && r.Header.Get(SearchingHeader) != ""
}
