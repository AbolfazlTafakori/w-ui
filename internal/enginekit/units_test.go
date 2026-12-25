package enginekit

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testBin, testData = "/usr/local/bin/wui", "/var/lib/wui"

// The installer and this build write the same units: a server updated from the
// panel's button and one updated by the script end up the same.
func TestTheProxyUnitsAreTheInstallersOwn(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(string(raw), "\r\n", "\n")
	units, err := Units(testBin, testData)
	if err != nil || len(units) != 2*len(agentUnits) {
		t.Fatalf("%d units, %v", len(units), err)
	}
	for name, got := range units {
		_, body, ok := strings.Cut(script, "cat >/etc/systemd/system/"+name+" <<HELPER\n")
		if !ok {
			t.Fatalf("install.sh does not write %s", name)
		}
		body, _, _ = strings.Cut(body, "\nHELPER\n")
		want := strings.NewReplacer("$BIN_PATH", testBin, "$DATA_DIR", testData).Replace(body) + "\n"
		if got != want {
			t.Errorf("%s differs from the installer's:\n--- here\n%s\n--- install.sh\n%s", name, got, want)
		}
	}
	for _, p := range []string{"relative/wui", "/a b", "/x\nExecStartPre=/bin/sh", "/var/%h", ""} {
		if _, err := Units(p, testData); !errors.Is(err, ErrUnitPath) {
			t.Errorf("binary %q: %v", p, err)
		}
		if _, err := Units(testBin, p); !errors.Is(err, ErrUnitPath) {
			t.Errorf("data directory %q: %v", p, err)
		}
	}
}

func TestTheProxyUnitsArePutInPlace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "wui-singbox.path"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var ran []string
	systemctl := func(args ...string) (string, error) { ran = append(ran, strings.Join(args, " ")); return "", nil }
	if UnitsInPlace(dir, testBin, testData) {
		t.Fatal("missing units were reported in place")
	}
	if err := InstallUnits(dir, testBin, testData, systemctl); err != nil {
		t.Fatal(err)
	}
	want := []string{"disable --now wui-singbox.path", "daemon-reload", "enable --now wui-singbox-agent.path", "enable --now wui-xray-agent.path", "enable --now wui-masque.path"}
	if !slices.Equal(ran, want) || !UnitsInPlace(dir, testBin, testData) {
		t.Fatalf("ran %q", ran)
	}
	ran = nil
	if err := InstallUnits(dir, testBin, testData, systemctl); err != nil || slices.Contains(ran, "daemon-reload") {
		t.Fatalf("again: %v, ran %q; want nothing written", err, ran)
	}
}

// After an update the agents still run the build that was replaced.
func TestAnAgentOnTheOldBuildIsRestarted(t *testing.T) {
	dir := t.TempDir()
	file := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	binary := file("wui")
	file("proc/10/exe") // another file: the old build
	if err := os.MkdirAll(filepath.Join(dir, "proc", "11"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(binary, filepath.Join(dir, "proc", "11", "exe")); err != nil {
		t.Fatal(err)
	}
	pids := map[string]string{"wui-xray-agent.service": "10\n", "wui-singbox-agent.service": "11\n", "wui-masque.service": "0\n"}
	var ran []string
	got, err := RestartStale(filepath.Join(dir, "proc"), binary, func(args ...string) (string, error) {
		if args[0] == "show" {
			return pids[args[len(args)-1]], nil
		}
		ran = append(ran, strings.Join(args, " "))
		return "", nil
	})
	if err != nil || !slices.Equal(got, []string{"wui-xray-agent"}) || !slices.Equal(ran, []string{"try-restart wui-xray-agent.service"}) {
		t.Fatalf("restarted %v (%q), %v; want the one on the old build", got, ran, err)
	}
}
