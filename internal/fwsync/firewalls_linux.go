//go:build linux

package fwsync

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Active is the firewalls on this server that are on: ufw when its status
// says active, firewalld when it is running. None is nothing to do.
func Active() []Firewall {
	var out []Firewall
	if path, err := exec.LookPath("ufw"); err == nil {
		if o, err := run(path, "status"); err == nil && strings.Contains(o, "Status: active") {
			out = append(out, ufw{path})
		}
	}
	if path, err := exec.LookPath("firewall-cmd"); err == nil {
		if o, err := run(path, "--state"); err == nil && strings.TrimSpace(o) == "running" {
			out = append(out, firewalld{path})
		}
	}
	return out
}

func run(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// ufw takes a port as "51820/udp" and a protocol as "proto gre from any to
// any"; a rule it adds says "Rule added", one it had says "Skipping".
type ufw struct{ path string }

func (ufw) Name() string { return "ufw" }

func (u ufw) spec(r Rule) []string {
	switch r.Proto {
	case "route":
		return []string{"from", r.From}
	case "dns":
		return []string{"from", r.From, "to", r.gateway(), "port", "53"}
	}
	if r.Port == 0 {
		return []string{"proto", r.Proto, "from", "any", "to", "any"}
	}
	return []string{r.String()}
}

// verb is "allow", or "route allow" for what passes through: ufw keeps the two
// apart, and "allow" alone is about what is for this server.
func (ufw) verb(r Rule, words ...string) []string {
	if r.Proto == "route" {
		return append([]string{"route"}, words...)
	}
	return words
}

func (u ufw) Allow(r Rule) (bool, error) {
	args := append(append(u.verb(r, "allow"), u.spec(r)...), "comment", "wui tunnel")
	out, err := run(u.path, args...)
	if err != nil {
		return false, err
	}
	return strings.Contains(out, "Rule added"), nil
}

func (u ufw) Has(r Rule) (bool, error) {
	out, err := run(u.path, "show", "added")
	if err != nil {
		return false, err
	}
	want := "ufw " + strings.Join(append(u.verb(r, "allow"), u.spec(r)...), " ")
	for _, line := range strings.Split(out, "\n") {
		line, _, _ = strings.Cut(strings.TrimSpace(line), " comment ")
		if line == want || strings.HasPrefix(line, want+" ") {
			return true, nil
		}
	}
	return false, nil
}

func (u ufw) Remove(r Rule) error {
	_, err := run(u.path, append(u.verb(r, "delete", "allow"), u.spec(r)...)...)
	return err
}

// firewalld is changed in what runs and in what it starts with, never by a
// reload: a reload would drop anything else only in what runs.
type firewalld struct{ path string }

func (firewalld) Name() string { return "firewalld" }

func (f firewalld) flag(verb string, r Rule) string {
	switch r.Proto {
	case "route":
		// Between the interfaces of one zone, which the tunnels and the network
		// card are in unless an operator moved them. On by default since
		// firewalld 1.0; a rule by range is a policy's, which cannot be added
		// without a reload. One switch for every tunnel: turned off with the
		// one it was turned on for, it is turned on again in the same pass
		// while any is left.
		return "--" + verb + "-forward"
	case "dns":
		family := "ipv4"
		if strings.Contains(r.From, ":") {
			family = "ipv6"
		}
		return fmt.Sprintf(`--%s-rich-rule=rule family="%s" source address="%s" destination address="%s" service name="dns" accept`, verb, family, r.From, r.gateway())
	}
	if r.Port == 0 {
		return "--" + verb + "-protocol=" + r.Proto
	}
	return "--" + verb + "-port=" + r.String()
}

func (f firewalld) Has(r Rule) (bool, error) {
	// firewall-cmd --query exits non-zero to say "no"; the answer is in
	// what it printed, which is read either way.
	out, _ := run(f.path, f.flag("query", r))
	return strings.TrimSpace(out) == "yes", nil
}

func (f firewalld) Allow(r Rule) (bool, error) {
	// Has reads the answer from what firewall-cmd printed; it returns no
	// error of its own.
	if ok, _ := f.Has(r); ok {
		return false, nil
	}
	if _, err := run(f.path, f.flag("add", r)); err != nil {
		return false, err
	}
	if _, err := run(f.path, "--permanent", f.flag("add", r)); err != nil {
		return true, err
	}
	return true, nil
}

func (f firewalld) Remove(r Rule) error {
	_, err1 := run(f.path, f.flag("remove", r))
	_, err2 := run(f.path, "--permanent", f.flag("remove", r))
	if err1 != nil {
		return err1
	}
	return err2
}
