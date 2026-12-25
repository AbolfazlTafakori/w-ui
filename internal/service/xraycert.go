package service

import (
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// For is the panel's certificate and key, when it has one in date for a name.
// Read from the files each time, so a renewed certificate is the one given.
func (c PanelCert) For(name string) (cert, key string, ok bool) {
	return panelCertFor(c, name, time.Now())
}

// checkXrayPanelCert refuses a TLS inbound the panel's certificate while there
// is none it could be given. Such an inbound came up with no certificate at
// all, was reported as running, and failed every handshake.
func (s *Interfaces) checkXrayPanelCert(p model.XrayParams, endpointHost string, local bool) error {
	if !p.WantsPanelCert() {
		return nil
	}
	if !local {
		return invalidField("xrayNative", "only an inbound on the panel's own server takes the panel's certificate: its key would have to go to the node with it. Give this one a certificate of its own")
	}
	name := p.TLSName(endpointHost)
	if _, _, ok := s.panelCert.For(name); !ok {
		return invalidField("xrayNative", "the panel has no certificate in date for %q. Issue one for that name, set the server name to the one it has, or turn the panel's certificate off and give the inbound its own", name)
	}
	return nil
}
