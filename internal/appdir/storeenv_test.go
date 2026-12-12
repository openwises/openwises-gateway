package appdir

import (
	"path/filepath"
	"testing"
)

// OPENWISES_GATEWAY_CONFIG_DIR / _CACHE_DIR name the store itself, before
// XDG_* and HOME.
func TestStoreDirsFromEnv(t *testing.T) {
	cfg, cache := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv(ConfigDirEnv, cfg)
	t.Setenv(CacheDirEnv, cache)
	if Config() != filepath.Clean(cfg) || Cache() != filepath.Clean(cache) {
		t.Fatalf("config %q cache %q", Config(), Cache())
	}
	t.Setenv(ConfigDirEnv, "relative/dir")
	if Config() == "relative/dir" {
		t.Fatal("a relative path was taken")
	}
}
