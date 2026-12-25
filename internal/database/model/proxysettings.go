package model

// ProxySettings is a proxy inbound's own settings, as one panel hands them to
// another: to the node that serves the inbound, and from a node whose tunnels
// are taken over. Embedded in both, so an inbound added here travels by every
// road or by none -- each road naming its protocols for itself, a proxy inbound
// on a node arrived there with no settings at all and served nobody.
//
// Only the inbound's own protocol's is set.
type ProxySettings struct {
	XrayNative *XrayParams      `json:"xrayNative,omitempty"`
	Hysteria2  *Hysteria2Params `json:"hysteria2,omitempty"`
	TUIC       *TUICParams      `json:"tuic,omitempty"`
	AnyTLS     *AnyTLSParams    `json:"anytls,omitempty"`
	ShadowTLS  *ShadowTLSParams `json:"shadowtls,omitempty"`
	MASQUE     *MASQUEParams    `json:"masque,omitempty"`
}

// ProxySettingsOf is an interface's, empty for one that is no proxy inbound.
func ProxySettingsOf(i Interface) ProxySettings {
	var out ProxySettings
	switch i.Protocol {
	case ProtocolXrayNative:
		out.XrayNative = &i.Xray.V
	case ProtocolHysteria2:
		out.Hysteria2 = &i.Hysteria2.V
	case ProtocolTUIC:
		out.TUIC = &i.TUIC.V
	case ProtocolAnyTLS:
		out.AnyTLS = &i.AnyTLS.V
	case ProtocolShadowTLS:
		out.ShadowTLS = &i.ShadowTLS.V
	case ProtocolMASQUE:
		out.MASQUE = &i.MASQUE.V
	}
	return out
}

// Put writes them onto an interface. What did not come is left as it is: a
// panel older than these fields sends none.
func (p ProxySettings) Put(i *Interface) {
	if p.XrayNative != nil {
		i.Xray = JSON(*p.XrayNative)
	}
	if p.Hysteria2 != nil {
		i.Hysteria2 = JSON(*p.Hysteria2)
	}
	if p.TUIC != nil {
		i.TUIC = JSON(*p.TUIC)
	}
	if p.AnyTLS != nil {
		i.AnyTLS = JSON(*p.AnyTLS)
	}
	if p.ShadowTLS != nil {
		i.ShadowTLS = JSON(*p.ShadowTLS)
	}
	if p.MASQUE != nil {
		i.MASQUE = JSON(*p.MASQUE)
	}
}

// RedactProxyKeys takes a proxy inbound's private keys out of it, for what
// leaves the panel. The halves customers are handed anyway -- public keys, and
// the passwords their links carry -- stay.
func (i *Interface) RedactProxyKeys() {
	switch i.Protocol {
	case ProtocolXrayNative:
		p := i.Xray.V
		p.Reality.PrivateKey, p.Reality.MLDSA65Seed = "", ""
		p.VlessEnc.PrivateKey, p.TLS.ECH.ServerKeys, p.TLS.Key = "", "", ""
		i.Xray = JSON(p)
	case ProtocolHysteria2:
		p := i.Hysteria2.V
		p.TLS.Key = ""
		i.Hysteria2 = JSON(p)
	case ProtocolTUIC:
		p := i.TUIC.V
		p.TLS.Key = ""
		i.TUIC = JSON(p)
	case ProtocolAnyTLS:
		p := i.AnyTLS.V
		p.TLS.Key = ""
		i.AnyTLS = JSON(p)
	case ProtocolMASQUE:
		p := i.MASQUE.V
		p.TLS.Key = ""
		i.MASQUE = JSON(p)
	}
}

// KeepKey is the key to store beside a certificate an edit sent: the one it
// came with, or, for the certificate already there sent back without its key --
// which the panel never shows -- the key already there.
func KeepKey(cert, key, oldCert, oldKey string) string {
	if key == "" && cert != "" && cert == oldCert {
		return oldKey
	}
	return key
}
