//go:build !windows

package gui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A second openwises-gateway on the same config finds the first one's lock held, a
// copy elsewhere (openwises-gateway-dev) has its own, and a lock whose holder ended,
// as when the Mac shuts down with openwises-gateway running, is free again (Crispin
// on Discord: two owgws after each boot).
func TestOneOwgwAtATime(t *testing.T) {
	dir := t.TempDir()
	if os.Getenv("OPENWISES_GATEWAY_HOLD_LOCK") != "" {
		if held, err := holdInstance(os.Getenv("OPENWISES_GATEWAY_HOLD_LOCK")); err != nil || !held {
			os.Exit(3)
		}
		os.Stdout.WriteString("held\n")
		select {}
	}
	lock := instanceLock(dir, "/Applications/OpenWises-Gateway.app/Contents/MacOS/openwises-gateway")
	if dev := instanceLock(dir, "/src/openwises-gateway/openwises-gateway-dev"); dev == lock {
		t.Fatal("openwises-gateway-dev shares the app's lock")
	}
	// every installed copy shares the lock: another openwises-gateway.app (one the
	// Mac reopens, one run translocated from Downloads) and Homebrew's of
	// any version (inaction on Discord: two birds after a restart)
	for _, other := range []string{
		"/Users/u/Downloads/openwises-gateway.app/Contents/MacOS/openwises-gateway",
		"/private/var/folders/x/T/AppTranslocation/1F2E/d/openwises-gateway.app/Contents/MacOS/openwises-gateway",
		"/opt/homebrew/Cellar/openwises-gateway/0.1.900/bin/openwises-gateway",
	} {
		if instanceLock(dir, other) != lock {
			t.Errorf("%s has a lock of its own", other)
		}
	}
	if filepath.Dir(lock) != dir {
		t.Fatalf("lock %s not in the config dir", lock)
	}

	// the first openwises-gateway: another process, killed as a shutdown would
	cmd := exec.Command(os.Args[0], "-test.run=^TestOneOwgwAtATime$")
	cmd.Env = append(os.Environ(), "OPENWISES_GATEWAY_HOLD_LOCK="+lock)
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 5)
	if _, err := out.Read(buf); err != nil || string(buf[:4]) != "held" {
		cmd.Process.Kill()
		t.Fatalf("the first openwises-gateway didn't take the lock: %q %v", buf, err)
	}
	if held, err := holdInstance(lock); err != nil || held {
		cmd.Process.Kill()
		t.Fatalf("a second openwises-gateway took the held lock: %v %v", held, err)
	}
	cmd.Process.Kill()
	cmd.Wait()
	if held, err := holdInstance(lock); err != nil || !held {
		t.Fatalf("the lock of a openwises-gateway that was killed stayed held: %v %v", held, err)
	}
	heldInstance.Close()
	heldInstance = nil
}
