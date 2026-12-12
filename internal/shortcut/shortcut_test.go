package shortcut

import "testing"

func TestTarget(t *testing.T) {
	for in, want := range map[string]string{
		`C:\Tools\openwises-gateway-windows-amd64.exe`:          `C:\Tools\openwises-gateway-windows-amd64.exe`,
		`C:\Tools\openwises-gateway.exe.old`:                    `C:\Tools\openwises-gateway.exe`,
		`C:\Tools\openwises-gateway.exe.old-3`:                  `C:\Tools\openwises-gateway.exe`,
		`C:\Tools\openwises-gateway.exe.new`:                    `C:\Tools\openwises-gateway.exe`,
		`C:\Tools\OPENWISES-GATEWAY.EXE.OLD`:                    `C:\Tools\OPENWISES-GATEWAY.EXE`,
		`C:\old\openwises-gateway.exe`:                          `C:\old\openwises-gateway.exe`,
		`C:\Tools\openwises-gateway.exe.older`:                  `C:\Tools\openwises-gateway.exe.older`,
		`/usr/local/bin/openwises-gateway`:                      `/usr/local/bin/openwises-gateway`,
		`C:\Users\me\Downloads\openwises-gateway (1).exe.old-2`: `C:\Users\me\Downloads\openwises-gateway (1).exe`,
	} {
		if got := Target(in); got != want {
			t.Errorf("Target(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStale(t *testing.T) {
	exe := "/tools/openwises-gateway.exe"
	for _, c := range []struct {
		target, dir string
		stale       bool
	}{
		{"", "", true}, // no shortcut yet
		{"/tools/openwises-gateway.exe", "/tools", false},    // already this one
		{"/TOOLS/OpenWises-Gateway.EXE", "/Tools/", false},   // the same, in another case
		{"/downloads/openwises-gateway.exe", "/tools", true}, // the exe was moved
		{"/tools/openwises-gateway.exe", "/downloads", true}, // starts in another folder
		{"/tools/openwises-gateway.exe", "", true},           // in no folder
	} {
		if got := Stale(c.target, c.dir, exe); got != c.stale {
			t.Errorf("Stale(%q, %q) = %v, want %v", c.target, c.dir, got, c.stale)
		}
	}
}
