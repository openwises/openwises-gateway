package cli

import (
	"fmt"

	"github.com/openwises/openwises-gateway/internal/provider"
	"github.com/openwises/openwises-gateway/internal/settings"
)

// accountsDiscoveryCmd is `openwises-gateway accounts discovery [on|off]` (#1535):
// whether openwises-gateway reads the agents' own sign-ins (their credential files,
// the Keychain) and serves them as subscriptions; Settings → Privacy's
// Subscription accounts. With no argument it says which is in effect.
func accountsDiscoveryCmd(args []string) error {
	if len(args) > 1 || len(args) == 1 && args[0] != "on" && args[0] != "off" {
		return fmt.Errorf("usage: openwises-gateway accounts discovery [on|off]")
	}
	if len(args) == 1 {
		s := settings.Load()
		s.NoAccountDiscovery = args[0] == "off"
		if err := settings.Save(s); err != nil {
			return err
		}
		provider.ForgetAccounts()
	}
	switch {
	case !settings.AccountDiscoveryOff():
		fmt.Println("account discovery is on: openwises-gateway reads your agents' sign-ins and serves them as subscriptions")
	case settings.Load().NoAccountDiscovery:
		fmt.Println("account discovery is off: openwises-gateway reads none of your agents' sign-ins and serves no subscription; API-key providers work as before")
	default:
		fmt.Println("account discovery is off for this run: OPENWISES_GATEWAY_NO_ACCOUNTS is set (saved: on)")
	}
	return nil
}
