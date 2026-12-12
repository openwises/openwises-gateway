package cli

import (
	"fmt"
	"runtime"

	"github.com/openwises/openwises-gateway/internal/autostart"
)

// openwises-gateway autostart [on|off]: whether openwises-gateway opens at login, in the tray.
func autostartCmd(args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: openwises-gateway autostart [on|off]")
	}
	if len(args) == 1 {
		switch args[0] {
		case "on", "off":
			if err := autostart.Set(args[0] == "on"); err != nil {
				return err
			}
		default:
			return fmt.Errorf("usage: openwises-gateway autostart [on|off]")
		}
	}
	if autostart.Enabled() {
		if runtime.GOOS == "android" {
			fmt.Println(green.Render("✓"), "openwises-gateway starts the gateway at boot (requires Termux:Boot)")
		} else {
			fmt.Println(green.Render("✓"), "openwises-gateway opens at login, in the tray")
		}
	} else {
		fmt.Println("openwises-gateway doesn't open at login")
	}
	return nil
}
