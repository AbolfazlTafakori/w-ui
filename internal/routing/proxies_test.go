package routing

import (
	"strings"
	"testing"
)

// chain is one chain of a program, between its braces.
func chain(t *testing.T, program, name string) string {
	t.Helper()
	_, rest, ok := strings.Cut(program, "chain "+name+" {")
	if !ok {
		t.Fatalf("no chain %s in:\n%s", name, program)
	}
	body, _, _ := strings.Cut(rest, "\n\t}")
	return body
}

// A proxy's customers are kept off this server itself, with tunnels or without;
// and off what is blocked for everyone, by the rule that is sing-box's alone.
func TestProxyCustomersAreKeptOffTheServer(t *testing.T) {
	bare, err := BuildRuleset(Policy{})
	if err != nil {
		t.Fatal(err)
	}
	p := customerPolicy()
	p.BlockAddrs = mustPrefixes(t, "10.0.0.0/8")
	p.BlockBitTorrent = true
	full, err := BuildRuleset(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{bare, full} {
		c := chain(t, out, "wui_proxies")
		if !strings.Contains(out, "127.0.0.0/8") || !strings.Contains(c, "ip daddr @self4 counter reject") || !strings.Contains(c, "ip6 daddr @self6 counter reject") {
			t.Fatalf("this server is open to proxy customers:\n%s", out)
		}
		// Nothing but what the engines marked: the panel, sshd and a fallback's
		// own connection to a local web server pass.
		if first := strings.Index(c, "accept\n\t\tip daddr"); first < 0 || strings.Index(c, "meta mark != {") > first {
			t.Fatalf("unmarked traffic is not let go first:\n%s", c)
		}
	}
	c := chain(t, full, "wui_proxies")
	if strings.Index(c, "@blocked4") < strings.Index(c, "meta mark != 0x00a80002 accept") {
		t.Fatalf("xray's customers are held to more than their inbound's routing says:\n%s", c)
	}
}
