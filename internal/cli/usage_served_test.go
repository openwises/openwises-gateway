package cli

import (
	"testing"

	stats "github.com/openwises/openwises-gateway/internal/usage"
)

// usage --csv keeps only what the gateway served: a row read from an
// agent's own session file is left out of the export admin totals use.
func TestUsageCSVLeavesOutSessionLogRows(t *testing.T) {
	rows := []stats.Row{{Record: stats.Record{Agent: "a", Output: 1}}, {Record: stats.Record{Agent: "b", Output: 99}, Source: "log"}}
	out := servedRows(rows)
	if len(out) != 1 || out[0].Agent != "a" {
		t.Fatalf("%+v", out)
	}
}
