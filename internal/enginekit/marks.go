package enginekit

// What a proxy's customers send leaves from a process of this server itself,
// not through a tunnel, so nothing told it from the server's own traffic: a
// customer asked for 127.0.0.1 and was connected to the server's database, to
// xray's own control port, to the counters they are billed by. Each engine marks
// the sockets it opens for a customer, and the panel's policy table keeps those
// off the server itself (package routing). A fallback to a web server on this
// machine is the engine's own connection, carries no mark, and goes on working.
//
// In the kernel rather than in the engines' rules alone: a name that resolves to
// 127.0.0.1 is only an address once the connection is made. The rules are there
// as well, for a server where the panel is not up yet.
//
// Clear of the panel's own marks for outbounds, 0x00a7____.
const (
	// MarkXray is on what an xray inbound's customers send. Which ranges they
	// are kept off is the inbound's own routing's to say; the server itself is
	// not.
	MarkXray uint32 = 0x00a80001
	// MarkSingbox is on what a sing-box inbound's customers send, which has no
	// routing of its own: the panel's blocks are held to it here.
	MarkSingbox uint32 = 0x00a80002
)

// SelfRanges are the addresses that are this machine, or its cloud's metadata
// service, whatever network it is on.
var SelfRanges = []string{"0.0.0.0/8", "127.0.0.0/8", "169.254.0.0/16", "::/127", "fe80::/10"}
