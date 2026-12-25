package main

import (
	"os"
	"path/filepath"
	"testing"
)

// clearWUI unsets the panel's variables for a test, and puts them back.
func clearWUI(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "") // restores the original at the end
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
}

// installedUnit is a service file standing in for the installed panel's.
func installedUnit(t *testing.T, body string) {
	t.Helper()
	old := unitFile
	t.Cleanup(func() { unitFile = old })
	unitFile = filepath.Join(t.TempDir(), "wui.service")
	if err := os.WriteFile(unitFile, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A command typed on a server with a panel reads that panel's database, not an
// empty one it makes in the directory it was typed in.
func TestACommandFindsTheInstalledPanel(t *testing.T) {
	clearWUI(t, "WUI_DATA_DIR", "WUI_DB_SOURCE", "WUI_DB_DRIVER", "WUI_LISTEN")
	dir := t.TempDir()
	env := filepath.Join(dir, "db.env")
	if err := os.WriteFile(env, []byte("# the database\nWUI_DB_DRIVER=postgres\nWUI_DB_SOURCE=\"postgres://u:p=w@h/db?a=b\"\nPATH=/nowhere\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	installedUnit(t, "[Service]\nUser=wui\nEnvironment=WUI_DATA_DIR=/srv/wui\nEnvironment=\"WUI_LISTEN=0.0.0.0:2053\"\n"+
		"EnvironmentFile=-"+env+"\nEnvironmentFile=-"+filepath.Join(dir, "gone.env")+"\nExecStart=/usr/local/bin/wui\n")
	path := os.Getenv("PATH")
	if err := useInstalledPanel(); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"WUI_DATA_DIR": "/srv/wui", "WUI_LISTEN": "0.0.0.0:2053",
		"WUI_DB_DRIVER": "postgres", "WUI_DB_SOURCE": "postgres://u:p=w@h/db?a=b", "PATH": path,
	} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

// A caller that says which panel it means -- the installer, the menu -- is
// taken at its word.
func TestACallersOwnDatabaseIsKept(t *testing.T) {
	clearWUI(t, "WUI_DB_SOURCE", "WUI_DB_DRIVER", "WUI_LISTEN")
	t.Setenv("WUI_DATA_DIR", "/mine")
	installedUnit(t, "Environment=WUI_DATA_DIR=/srv/wui\nEnvironment=WUI_LISTEN=0.0.0.0:1\n")
	if err := useInstalledPanel(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("WUI_DATA_DIR") != "/mine" || os.Getenv("WUI_LISTEN") != "" {
		t.Errorf("another panel's settings were mixed in: %q %q", os.Getenv("WUI_DATA_DIR"), os.Getenv("WUI_LISTEN"))
	}
}
