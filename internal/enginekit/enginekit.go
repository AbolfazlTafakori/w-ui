// Package enginekit is what the root agents that run a proxy engine share: how
// one inbound the engine will not take is kept from taking the others down.
//
// xray and sing-box each serve every inbound of a server from one process and
// one configuration. A setting this version of the engine refuses, or a port
// another program holds, therefore ended all of them -- and every customer on
// them -- over the one that was wrong.
package enginekit

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
)

// Split finds which inbounds an engine takes. try builds and checks a
// configuration of the ones given. Whole, they are tried once; only when that
// is refused is each tried on its own, and those refused left out, with why.
//
// An error means none can be served, or that they are refused together and no
// one of them alone is at fault: then nothing is known to be better than what
// is running.
func Split[I any](all []I, id func(I) uint, try func([]I) error) (keep []I, refused map[uint]string, err error) {
	whole := try(all)
	if whole == nil {
		return all, nil, nil
	}
	refused = map[uint]string{}
	for _, one := range all {
		if err := try([]I{one}); err != nil {
			refused[id(one)] = err.Error()
			continue
		}
		keep = append(keep, one)
	}
	if len(keep) == 0 || len(refused) == 0 {
		return nil, nil, whole
	}
	if err := try(keep); err != nil {
		return nil, nil, err
	}
	return keep, refused, nil
}

// PortHeld says who cannot be served because another program is on their port:
// "" when the port is free. Asked while the engine is down, when any port in
// use is somebody else's, and by root, whom no port is refused.
func PortHeld(listen string, port int, networks []string) string {
	addr := net.JoinHostPort(listen, strconv.Itoa(port))
	for _, n := range networks {
		var err error
		if n == "tcp" {
			var l net.Listener
			if l, err = net.Listen("tcp", addr); err == nil {
				_ = l.Close()
			}
		} else {
			var c net.PacketConn
			if c, err = net.ListenPacket("udp", addr); err == nil {
				_ = c.Close()
			}
		}
		if err != nil {
			var sys *os.SyscallError
			why := err.Error()
			if errors.As(err, &sys) {
				why = sys.Err.Error()
			}
			return fmt.Sprintf("%s port %d cannot be taken: %s", n, port, why)
		}
	}
	return ""
}
