package api

import (
	"net/http"
	"sort"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// The route table is data, not a sequence of registration calls.
//
// The panel documents its own API, and hand-written documentation for an API
// rots the first time an endpoint moves. Registering and documenting from one
// table means the page can only ever describe routes that exist, and a new
// endpoint is documented by being added.

// Route is one endpoint.
type Route struct {
	Method string `json:"method"`
	Path   string `json:"path"`

	// Group is the heading it appears under.
	Group string `json:"group"`

	// Summary says what it does, in one line, from the caller's point of view.
	Summary string `json:"summary"`

	// Auth reports whether a bearer token is required.
	Auth bool `json:"auth"`

	// Operator marks what only a signed-in administrator may do. An API
	// token is a machine's -- another panel using this one as a node -- and
	// a machine has no business changing who administers this panel,
	// minting further tokens, restoring backups or registering nodes: a
	// token that leaked would otherwise be a way to keep the door open.
	Operator bool `json:"operator,omitempty"`

	// Body is an example request body, if it takes one.
	Body string `json:"body,omitempty"`

	// Note carries anything a caller would otherwise learn the hard way.
	Note string `json:"note,omitempty"`

	handler http.HandlerFunc
}

// routes builds the table. It is a method because the handlers are bound to
// the server.
func (s *Server) routes() []Route {
	return []Route{
		// ── Signing in ──
		{Method: "POST", Path: "/api/auth/login", Group: "Authentication",
			Summary: "Exchange a username and password for a token.",
			Body:    `{"username":"admin","password":"…","code":"123456"}`,
			Note: "The code is only needed when two-factor is on. Without it the " +
				"reply is {\"needCode\":true} and no session is created.",
			handler: s.handleLogin},
		{Method: "GET", Path: "/api/meta", Group: "Authentication",
			Summary: "What this server supports, for the sign-in page.",
			handler: s.handleMeta},
		{Method: "GET", Path: "/api/i18n/{locale}", Group: "Authentication",
			Summary: "Interface strings for a language.",
			handler: s.handleMessages},

		{Method: "GET", Path: "/api/auth/me", Group: "Authentication", Auth: true, Operator: true,
			Summary: "The signed-in administrator.", handler: s.handleMe},
		{Method: "PATCH", Path: "/api/auth/me", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Change your own preferences.", Body: `{"locale":"fa"}`,
			handler: s.handleUpdateMe},
		{Method: "POST", Path: "/api/auth/password", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Change your username, your password, or both.",
			Body:    `{"currentPassword":"…","newUsername":"…","newPassword":"…"}`,
			Note:    "Every session ends, including this one.",
			handler: s.handleChangePassword},
		{Method: "POST", Path: "/api/auth/totp/start", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Begin enrolling a second factor. Returns a secret and an otpauth URI.",
			Note:    "Nothing is stored until the code is confirmed.",
			handler: s.handleTOTPStart},
		{Method: "POST", Path: "/api/auth/totp/confirm", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Prove the code works and store the secret.",
			Body:    `{"secret":"…","code":"123456"}`, handler: s.handleTOTPConfirm},
		{Method: "POST", Path: "/api/auth/totp/disable", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Turn the second factor off.", Body: `{"password":"…"}`,
			Note:    "The password is required again, so a borrowed session cannot remove it.",
			handler: s.handleTOTPDisable},

		// ── Customers ──
		{Method: "GET", Path: "/api/clients", Group: "Customers", Auth: true,
			Summary: "List customers. Takes page, perPage, search, status, group and sort.",
			handler: s.handleListClients},
		{Method: "POST", Path: "/api/clients", Group: "Customers", Auth: true,
			Summary: "Create a customer and their devices.",
			Body: `{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,` +
				`"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}`,
			Note: "interfaceIds is every server this customer may use; their allowance, " +
				"expiry and device limit are shared across all of them, so one being " +
				"blocked leaves the rest working on the same purchase. interfaceId still " +
				"works for one server. Set startOnFirstUse with durationDays to begin " +
				"the clock on first connection.",
			handler: s.handleCreateClient},
		{Method: "GET", Path: "/api/clients/{id}", Group: "Customers", Auth: true,
			Summary: "One customer with their devices.", handler: s.handleGetClient},
		{Method: "GET", Path: "/api/clients/{id}/profiles", Group: "Customers", Auth: true,
			Summary: "Every configuration of every device a customer holds, in one answer.",
			Note: "What GET /api/devices/{id}/profiles gives for each device, all at once: " +
				"the customer, each tunnel and its hosts read once rather than once a device.",
			handler: s.handleClientProfiles},
		{Method: "PATCH", Path: "/api/clients/{id}", Group: "Customers", Auth: true,
			Summary: "Change a customer's plan, status, or which servers they reach.",
			Body:    `{"quotaBytes":21474836480,"status":"active","interfaceIds":[1,3]}`,
			Note: "Sending interfaceIds replaces the set of servers: one added issues " +
				"credentials there for every device they hold, one removed deletes " +
				"those credentials. Their usage and expiry are untouched.",
			handler: s.handleUpdateClient},
		{Method: "DELETE", Path: "/api/clients/{id}", Group: "Customers", Auth: true,
			Summary: "Delete a customer and release their addresses.",
			handler: s.handleDeleteClient},
		{Method: "POST", Path: "/api/clients/{id}/devices", Group: "Customers", Auth: true,
			Summary: "Issue another device, on every server this customer reaches.",
			Body:    `{"name":"Tablet"}`,
			Note:    "Returns one account per server. The device limit counts devices, not accounts.",
			handler: s.handleAddDevice},
		{Method: "POST", Path: "/api/clients/{id}/rotate-keys", Group: "Customers", Auth: true,
			Summary: "Issue fresh credentials for this customer's files: a new WireGuard key pair and preshared key, a new OpenVPN password. Everything handed out before stops working within seconds. Addresses, usernames and usage are kept. An empty body rotates every file; user narrows it to one user's files, protocol to one kind, accountIds to named files, and subToken rotates the subscription link with them.",
			Body:    `{"accountIds":[],"user":0,"protocol":"","subToken":false}`, handler: s.handleRotateKeys},
		{Method: "POST", Path: "/api/clients/{id}/reset", Group: "Customers", Auth: true,
			Summary: "Set one customer's usage back to zero.", handler: s.handleResetTraffic},
		{Method: "GET", Path: "/api/clients/{id}/configs", Group: "Customers", Auth: true,
			Summary: "Every device's configuration, as a zip. Add ?format=base64 or " +
				"?format=plain for the subscription formats instead.",
			handler: s.handleClientConfigs},

		{Method: "POST", Path: "/api/clients/bulk", Group: "Customers", Auth: true,
			Summary: "Enable, disable, reset or delete many at once.",
			Body:    `{"action":"disable","ids":[1,2,3]}`, handler: s.handleBulk},
		{Method: "POST", Path: "/api/clients/servers/attach", Group: "Clients", Auth: true,
			Summary: "Give the selected customers these servers, keeping the ones they have.",
			Body:    `{"ids":[1,2,3],"interfaceIds":[2]}`,
			Note: "Adds rather than replaces: a customer keeps every server they had, " +
				"because the reason for having several is that one being blocked leaves the rest.",
			handler: s.handleAttachServers},
		{Method: "POST", Path: "/api/clients/servers/detach", Group: "Clients", Auth: true,
			Summary: "Take these servers away from the selected customers.",
			Body:    `{"ids":[1,2,3],"interfaceIds":[1]}`,
			Note:    "A customer who would be left with no server at all is refused and named.",
			handler: s.handleDetachServers},
		{Method: "POST", Path: "/api/clients/adjust", Group: "Customers", Auth: true,
			Summary: "Extend or change the plan of many at once.",
			Body:    `{"ids":[1,2],"addDays":30,"quotaBytes":53687091200}`,
			Note:    "addDays on an expired customer counts from now, not from their old date.",
			handler: s.handleAdjust},
		{Method: "POST", Path: "/api/clients/extend", Group: "Customers", Auth: true,
			Summary: "Add time or traffic to the selected customers, or take it back.",
			Body: `{"ids":[1,2],"kind":"time","months":0,"days":3,"hours":12}` +
				` or {"ids":[1,2],"kind":"traffic","gb":10,"subtract":false}`,
			Note: "A month is 30 days; traffic counts in 1024s. Customers without a " +
				"limit are passed over. Time moves each customer's own end date; " +
				"a plan that starts on first connection and has not started is " +
				"passed over unless includeWaiting is set. Traffic taken back stops " +
				"at what the customer has used. dryRun says what would happen.",
			handler: s.handleExtend},
		{Method: "POST", Path: "/api/clients/transfer", Group: "Customers", Auth: true,
			Summary: "Hand customers to another operator, or back to the owner.",
			Body:    `{"ids":[1,2],"to":7,"carryUsage":false}`,
			Note: "The owner hands any customer to anyone; an admin, between themselves " +
				"and their own resellers; a reseller, nothing. The receiver's users are " +
				"taken as for a sale -- refused if they have not got them -- and the customers " +
				"must fit their rules of sale. They are put on exactly the receiver's " +
				"servers -- kept, added, or taken off -- unless the receiver is the owner " +
				"or an admin on every tunnel, who keep what they have. " +
				"Traffic counts to the receiver from the move on; carryUsage counts what " +
				"was used before as well. Links and credentials are untouched. dryRun " +
				"says what would happen.",
			handler: s.handleTransfer},
		{Method: "GET", Path: "/api/clients/ids", Group: "Customers", Auth: true,
			Summary: "Every customer the list's filter matches, across every page.",
			Note:    "Takes the same query as GET /api/clients; what \"select all\" selects.",
			handler: s.handleMatchingIDs},
		{Method: "POST", Path: "/api/clients/reset-all", Group: "Customers", Auth: true,
			Summary: "Set every customer's usage back to zero.", handler: s.handleResetAll},
		{Method: "POST", Path: "/api/clients/purge", Group: "Customers", Auth: true,
			Summary: "Delete every customer with a given status.",
			Body:    `{"status":"expired"}`, handler: s.handlePurge},
		{Method: "POST", Path: "/api/clients/batch", Group: "Customers", Auth: true,
			Summary: "Create many customers from one template.",
			Body:    `{"prefix":"user","count":25,"interfaceId":1,"quotaBytes":10737418240}`,
			handler: s.handleCreateBatch},
		{Method: "GET", Path: "/api/clients/export", Group: "Customers", Auth: true,
			Summary: "Download the customer list.",
			Note:    "Carries no keys or usage counters: it records who was sold what.",
			handler: s.handleExport},
		{Method: "POST", Path: "/api/clients/import", Group: "Customers", Auth: true,
			Summary: "Load a customer list back.",
			Body:    `{"interfaceId":1,"onConflict":"skip","clients":[…]}`,
			Note:    "onConflict is skip, rename or replace. Skip is the default and never overwrites.",
			handler: s.handleImport},

		// ── Devices ──
		{Method: "GET", Path: "/api/devices/{id}/profile", Group: "Devices", Auth: true,
			Summary: "The configuration for one device. Add ?download=1 for the file itself.",
			handler: s.handleProfile},
		{Method: "GET", Path: "/api/devices/{id}/profiles", Group: "Devices", Auth: true,
			Summary: "Every configuration a device is handed: one per host on its interface, named after the host.",
			handler: s.handleProfiles},
		{Method: "DELETE", Path: "/api/devices/{id}", Group: "Devices", Auth: true,
			Summary: "Remove a device and free its address.", handler: s.handleRemoveDevice},
		{Method: "GET", Path: "/api/l2tp/devices", Group: "Devices", Auth: true,
			Summary: "Every system, router and modem there is an L2TP guide for, and which list it is in.",
			Note:    "group is device, router (with IPsec) or plain (without IPsec, listed only on a tunnel that accepts it). A device's own fields, filled in, are the guides of its profiles.",
			handler: s.handleL2TPDevices},

		// ── Being a node ──
		//
		// What another panel calls when it is using this one as a node. Same
		// API and same token as everything else: a node is another W-UI panel,
		// so there is one implementation to secure rather than a second
		// protocol that only runs one way.
		{Method: "POST", Path: "/api/node/sync", Group: "Nodes", Auth: true,
			Summary: "Take the desired state for one tunnel and make this panel match it.",
			Body: `{"interface":{"originId":1,"name":"wg0","protocol":"wireguard",` +
				`"listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"de.example.com"},` +
				`"clients":[{"originId":7,"enabled":true,"accounts":[…]}]}`,
			Note: "The whole state every time, never a command, so a node that was " +
				"unreachable catches up on its next successful call and a sync that " +
				"arrives twice does nothing the second time. Carries no allowance, " +
				"expiry or customer name: enabled is the only enforcement a node needs.",
			// Both halves when this panel has been told which authority to
			// trust: the token says the caller knows a secret, the certificate
			// says which machine it is.
			handler: s.requireManagingPanel(s.handleNodeSync)},
		{Method: "POST", Path: "/api/node/usage", Group: "Nodes", Auth: true,
			Summary: "Report what each customer spent here, and reset the counters.",
			Note: "A read that resets, in one transaction. The panel asking adds these " +
				"to a total spanning every node, so a figure returned twice would bill " +
				"a customer for traffic they never sent.",
			handler: s.requireManagingPanel(s.handleNodeUsage)},
		{Method: "POST", Path: "/api/node/sessions", Group: "Nodes", Auth: true,
			Summary: "Report which managed credentials are live here right now.",
			Note: "A few bytes per live session, asked every few seconds, so the " +
				"panel can hold a customer to their connections at once across " +
				"every server. Each entry names the account by its id on the panel, " +
				"how many devices it is carrying, and how long it has been live.",
			handler: s.requireManagingPanel(s.handleNodeSessions)},
		{Method: "POST", Path: "/api/node/hold", Group: "Nodes", Auth: true,
			Summary: "Hold devices off until a time, on the panel's decision.",
			Body:    `{"holds":[{"originId":12,"until":"2026-01-01T12:00:00Z"}]}`,
			Note: "The panel that owns a customer has counted more connections than " +
				"their plan allows and named the newest. Its session here is ended " +
				"and its peer kept off until then.",
			handler: s.requireManagingPanel(s.handleNodeHold)},
		{Method: "POST", Path: "/api/node/handover", Group: "Nodes", Auth: true,
			Summary: "This panel's own tunnels and customers, in full, for the managing panel to bring in.",
			Note: "Keys, passwords and plans included: the managing panel makes the same records, so " +
				"nothing a customer holds changes. Only tunnels this panel made itself; none it was handed.",
			handler: s.requireManagingPanel(s.handleNodeHandover)},
		{Method: "POST", Path: "/api/node/handover/claim", Group: "Nodes", Auth: true,
			Summary: "Mark the tunnels, customers and files the managing panel took over as managed, under its ids.",
			Body:    `{"tunnels":[{"localId":3,"originId":41}],"clients":[{"localId":9,"originId":120,"used":1048576}],"accounts":[{"localId":15,"originId":388}]}`,
			Note: "All of it or none: a tunnel goes with every customer on it, since the next sync " +
				"removes whoever it does not carry. The counters handed over are taken off this panel's, so they are not charged twice.",
			handler: s.requireManagingPanel(s.handleNodeHandoverClaim)},

		// ── Interfaces ──
		{Method: "GET", Path: "/api/interfaces", Group: "Interfaces", Auth: true,
			Summary: "List the tunnels on this server.", handler: s.handleListInterfaces},
		{Method: "POST", Path: "/api/interfaces", Group: "Interfaces", Auth: true, Operator: true,
			Summary: "Create a tunnel. Keys and certificates are generated here.",
			Body: `{"name":"wg0","protocol":"wireguard","listenPort":51820,` +
				`"subnet":"10.66.0.0/16","endpointHost":"vpn.example.com","natInterface":"eth0"}`,
			handler: s.handleCreateInterface},
		{Method: "GET", Path: "/api/interfaces/awg-draw", Group: "Interfaces", Auth: true,
			Summary: "Draw an AmneziaWG obfuscation profile for a tunnel on a server, unlike its other tunnels.",
			Note: "Query: nodeId (0 = this server), mtu (0 = the one that fits the server), level (modern or classic), except " +
				"(the tunnel it is for, when it exists). Sized for the server's way out: the answer carries linkMtu, " +
				"what that link carries, and mtu, the tunnel MTU that fits it; neither is part of the profile. " +
				"Nothing is stored: the form shows it, and it is sent back with the tunnel.",
			handler: s.handleDrawAWG},
		{Method: "PATCH", Path: "/api/interfaces/{id}", Group: "Interfaces", Auth: true, Operator: true,
			Summary: "Change a tunnel. transport is OpenVPN only and moves every " +
				"customer on it, who then need their configuration again.",
			Body:    `{"dns":"1.1.1.1","mtu":1420,"transport":"tcp"}`,
			handler: s.handleUpdateInterface},
		{Method: "GET", Path: "/api/interfaces/{id}/profile", Group: "Interfaces", Auth: true,
			Summary: "The one OpenVPN file for this tunnel, the same for every customer on it.",
			Note: "OpenVPN only. Hand it out once; sell access by creating credentials. " +
				"A WireGuard profile is per device and comes from /api/devices/{id}/profile.",
			handler: s.handleInterfaceProfile},
		{Method: "POST", Path: "/api/interfaces/{id}/restart", Group: "Interfaces", Auth: true, Operator: true,
			Summary: "Reopen a tunnel's driver without restarting the panel.",
			Note: "For a tunnel that failed to come up — a taken port, a missing tool. " +
				"Restarting the panel instead would disconnect every customer on every " +
				"other interface to fix one.",
			handler: s.handleRestartInterface},
		{Method: "DELETE", Path: "/api/interfaces/{id}", Group: "Interfaces", Auth: true, Operator: true,
			Summary: "Delete a tunnel and everything on it.",
			handler: s.handleDeleteInterface},

		// ── Groups ──
		{Method: "GET", Path: "/api/groups", Group: "Groups", Auth: true,
			Summary: "Groups with their totals.", handler: s.handleListGroups},
		{Method: "GET", Path: "/api/groups/names", Group: "Groups", Auth: true,
			Summary: "Just the names, for a picker.", handler: s.handleGroupNames},
		{Method: "POST", Path: "/api/groups", Group: "Groups", Auth: true,
			Summary: "Create a group, with or without anybody in it.",
			Body:    `{"name":"reseller-a","note":"north region"}`,
			handler: s.handleCreateGroup},
		{Method: "POST", Path: "/api/groups/delete", Group: "Groups", Auth: true,
			Summary: "Delete a group. Its customers are ungrouped, not deleted.",
			Body:    `{"name":"reseller-a"}`,
			Note:    "Deleting the customers as well is a separate action on the clients page.",
			handler: s.handleDeleteGroup},
		{Method: "POST", Path: "/api/groups/rename", Group: "Groups", Auth: true,
			Summary: "Rename a group.", Body: `{"from":"reseller-a","to":"reseller-north"}`,
			handler: s.handleRenameGroup},
		{Method: "POST", Path: "/api/groups/assign", Group: "Groups", Auth: true,
			Summary: "Add customers to a group, or with remove take them out of it; their other groups stay.", Body: `{"group":"reseller-a","ids":[1,2],"remove":false}`,
			handler: s.handleAssignGroup},
		{Method: "POST", Path: "/api/groups/action", Group: "Groups", Auth: true,
			Summary: "Act on every member of a group.",
			Body:    `{"group":"reseller-a","action":"disable"}`, handler: s.handleGroupAction},

		// ── Outbounds ──
		{Method: "GET", Path: "/api/outbounds", Group: "Outbounds", Auth: true,
			Summary: "Every way out of this server, in the order they are tried.",
			handler: s.handleListOutbounds},
		{Method: "POST", Path: "/api/outbounds", Group: "Outbounds", Auth: true,
			Summary: "Add a way out: another WireGuard server, or a SOCKS or HTTP proxy.",
			Body:    `{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","privateKey":"…","peerPubKey":"…","hopAddress":"10.9.0.2/32"}`,
			Note:    "The two built-in outbounds, direct and blocked, cannot be created or removed.",
			handler: s.handleCreateOutbound},
		{Method: "PATCH", Path: "/api/outbounds/{id}", Group: "Outbounds", Auth: true,
			Summary: "Change an outbound. Renaming it moves every rule that points at it.",
			Body:    `{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","enabled":true}`,
			Note:    "Blank secrets leave the stored ones alone.",
			handler: s.handleUpdateOutbound},
		{Method: "DELETE", Path: "/api/outbounds/{id}", Group: "Outbounds", Auth: true,
			Summary: "Remove an outbound. Refused while routing rules still point at it.",
			handler: s.handleDeleteOutbound},
		{Method: "POST", Path: "/api/outbounds/order", Group: "Outbounds", Auth: true,
			Summary: "Set the order outbounds are listed in.",
			Body:    `{"ids":[1,4,2,3]}`,
			handler: s.handleReorderOutbounds},
		{Method: "POST", Path: "/api/outbounds/{id}/check", Group: "Outbounds", Auth: true,
			Summary: "Measure how long one outbound takes to answer.",
			Note:    "A WireGuard endpoint is UDP; what is measured is whether the host is reachable, not whether the tunnel is up.",
			handler: s.handleCheckOutbound},
		{Method: "POST", Path: "/api/outbounds/check", Group: "Outbounds", Auth: true,
			Summary: "Measure every outbound at once.",
			handler: s.handleCheckAllOutbounds},
		{Method: "POST", Path: "/api/outbounds/{id}/reset", Group: "Outbounds", Auth: true,
			Summary: "Zero one outbound's traffic counters.",
			handler: s.handleResetOutboundTraffic},
		{Method: "POST", Path: "/api/outbounds/reset", Group: "Outbounds", Auth: true,
			Summary: "Zero every outbound's traffic counters.",
			handler: s.handleResetAllOutboundTraffic},
		{Method: "POST", Path: "/api/routing/apply", Group: "Outbounds", Auth: true,
			Summary: "Push the outbounds and routing rules into the kernel now.",
			Note:    "The panel does this on its own every few seconds; this is the same job, done at once.",
			handler: s.handleApplyRouting},

		{Method: "POST", Path: "/api/outbounds/parse", Group: "Outbounds", Auth: true,
			Summary: "Read a share link, a WireGuard .conf, an OpenVPN profile or an Xray outbound JSON into an outbound.",
			Body:    `{"text":"vless://..."}`,
			handler: s.handleParseOutbound},
		{Method: "GET", Path: "/api/outbounds/{id}/config", Group: "Outbounds", Auth: true,
			Summary: "The profile or Xray outbound object an outbound runs from.",
			handler: s.handleOutboundConfig},
		{Method: "POST", Path: "/api/wgkey", Group: "Outbounds", Auth: true,
			Summary: "Make a WireGuard key pair, or derive the public key of a private one.",
			Body:    `{"privateKey":""}`,
			handler: s.handleWGKey},

		// ── Outbound subscriptions ──
		{Method: "GET", Path: "/api/outbound-subs", Group: "Outbounds", Auth: true,
			Summary: "List the outbound subscriptions.",
			handler: s.handleListOutboundSubs},
		{Method: "POST", Path: "/api/outbound-subs", Group: "Outbounds", Auth: true,
			Summary: "Add a subscription and fetch it.",
			Body:    `{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true,"allowPrivate":false,"prepend":false}`,
			handler: s.handleCreateOutboundSub},
		{Method: "PATCH", Path: "/api/outbound-subs/{id}", Group: "Outbounds", Auth: true,
			Summary: "Change a subscription.",
			Body:    `{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true}`,
			handler: s.handleUpdateOutboundSub},
		{Method: "DELETE", Path: "/api/outbound-subs/{id}", Group: "Outbounds", Auth: true,
			Summary: "Remove a subscription and the outbounds it produced.",
			handler: s.handleDeleteOutboundSub},
		{Method: "POST", Path: "/api/outbound-subs/order", Group: "Outbounds", Auth: true,
			Summary: "Set the order subscriptions are listed in.",
			Body:    `{"ids":[2,1]}`,
			handler: s.handleReorderOutboundSubs},
		{Method: "POST", Path: "/api/outbound-subs/preview", Group: "Outbounds", Auth: true,
			Summary: "Fetch a URL and show what it would produce, without saving.",
			Body:    `{"url":"https://example.com/list","tagPrefix":"hk-"}`,
			handler: s.handlePreviewOutboundSub},
		{Method: "POST", Path: "/api/outbound-subs/{id}/refresh", Group: "Outbounds", Auth: true,
			Summary: "Fetch one subscription now.",
			handler: s.handleRefreshOutboundSub},
		{Method: "POST", Path: "/api/outbound-subs/refresh", Group: "Outbounds", Auth: true,
			Summary: "Fetch every enabled subscription now.",
			handler: s.handleRefreshAllOutboundSubs},

		// ── Providers ──
		{Method: "GET", Path: "/api/providers/warp", Group: "Outbounds", Auth: true,
			Summary: "The WARP device, its record at Cloudflare, and the outbound made from it.",
			handler: s.handleWarpState},
		{Method: "POST", Path: "/api/providers/warp/register", Group: "Outbounds", Auth: true,
			Summary: "Register a new WARP device.",
			handler: s.handleWarpRegister},
		{Method: "POST", Path: "/api/providers/warp/license", Group: "Outbounds", Auth: true,
			Summary: "Attach a WARP+ licence key to the device.",
			Body:    `{"license":"xxxxxxxx-xxxxxxxx-xxxxxxxx"}`,
			handler: s.handleWarpLicense},
		{Method: "POST", Path: "/api/providers/warp/change-ip", Group: "Outbounds", Auth: true,
			Summary: "Register a fresh key so WARP hands out a new address.",
			handler: s.handleWarpChangeIP},
		{Method: "POST", Path: "/api/providers/warp/outbound", Group: "Outbounds", Auth: true,
			Summary: "Make, or renew, the WireGuard hop that leaves through WARP.",
			handler: s.handleWarpOutbound},
		{Method: "DELETE", Path: "/api/providers/warp", Group: "Outbounds", Auth: true,
			Summary: "Forget the WARP device.",
			handler: s.handleWarpDelete},
		{Method: "GET", Path: "/api/providers/nord", Group: "Outbounds", Auth: true,
			Summary: "The NordVPN account and the outbounds made from it.",
			handler: s.handleNordState},
		{Method: "POST", Path: "/api/providers/nord/login", Group: "Outbounds", Auth: true,
			Summary: "Fetch the NordLynx key with an access token.",
			Body:    `{"token":"..."}`,
			handler: s.handleNordLogin},
		{Method: "POST", Path: "/api/providers/nord/key", Group: "Outbounds", Auth: true,
			Summary: "Store a NordLynx private key typed in by hand.",
			Body:    `{"privateKey":"..."}`,
			handler: s.handleNordSetKey},
		{Method: "POST", Path: "/api/providers/nord/countries", Group: "Outbounds", Auth: true,
			Summary: "Countries with WireGuard servers.",
			handler: s.handleNordCountries},
		{Method: "POST", Path: "/api/providers/nord/servers", Group: "Outbounds", Auth: true,
			Summary: "One country's WireGuard servers.",
			Body:    `{"countryId":81}`,
			handler: s.handleNordServers},
		{Method: "POST", Path: "/api/providers/nord/outbound", Group: "Outbounds", Auth: true,
			Summary: "Make, or renew, the hop to one NordVPN server.",
			Body:    `{"hostname":"de1234.nordvpn.com","publicKey":"..."}`,
			handler: s.handleNordOutbound},
		{Method: "DELETE", Path: "/api/providers/nord", Group: "Outbounds", Auth: true,
			Summary: "Forget the NordVPN account.",
			handler: s.handleNordLogout},
		{Method: "GET", Path: "/api/providers/pia", Group: "Outbounds", Auth: true,
			Summary: "The PIA account and the outbounds made from it.",
			handler: s.handlePIAState},
		{Method: "POST", Path: "/api/providers/pia/login", Group: "Outbounds", Auth: true,
			Summary: "Trade a PIA username and password for a token.",
			Body:    `{"username":"p1234567","password":"..."}`,
			handler: s.handlePIALogin},
		{Method: "POST", Path: "/api/providers/pia/regions", Group: "Outbounds", Auth: true,
			Summary: "PIA's regions and their WireGuard servers.",
			handler: s.handlePIARegions},
		{Method: "POST", Path: "/api/providers/pia/outbound", Group: "Outbounds", Auth: true,
			Summary: "Register a key with one PIA server and make, or renew, the hop to it.",
			Body:    `{"regionId":"de_frankfurt","hostname":"frankfurt401"}`,
			handler: s.handlePIAOutbound},
		{Method: "DELETE", Path: "/api/providers/pia", Group: "Outbounds", Auth: true,
			Summary: "Forget the PIA account.",
			handler: s.handlePIALogout},

		// ── The engine ──
		{Method: "GET", Path: "/api/engine", Group: "Engine", Auth: true,
			Summary: "The engine settings, the defaults, and where the resolver answers.",
			handler: s.handleGetEngine},
		{Method: "PUT", Path: "/api/engine", Group: "Engine", Auth: true,
			Summary: "Save the engine settings. Most apply at once; the collection interval and log format at the next restart.",
			Body:    `{"domainStrategy":"AsIs","outboundTestUrl":"https://www.cloudflare.com/cdn-cgi/trace","dns":{"enabled":true,"servers":[{"address":"1.1.1.1"}]}}`,
			handler: s.handleSaveEngine},
		{Method: "POST", Path: "/api/engine/reset", Group: "Engine", Auth: true,
			Summary: "Put the engine settings back to their defaults.",
			handler: s.handleResetEngine},
		{Method: "GET", Path: "/api/template", Group: "Engine", Auth: true, Operator: true,
			Summary: "The whole configuration as one JSON document: inbounds, outbounds, routing, balancers, DNS.",
			handler: s.handleGetTemplate},
		{Method: "PUT", Path: "/api/template", Group: "Engine", Auth: true, Operator: true,
			Summary: "Apply a configuration document. Takes section=complete|inbounds|outbounds|routing.",
			Body:    `{"inbounds":[…],"outbounds":[…],"routing":{"basic":{…},"rules":[…]},"balancers":[…],"dns":{…}}`,
			Note:    "Rows are matched by name or tag: known ones are updated, new ones created. Nothing is deleted.",
			handler: s.handleApplyTemplate},

		// ── Routing ──
		{Method: "GET", Path: "/api/routing", Group: "Routing", Auth: true,
			Summary: "The whole policy: the switches, the lists, and the rules in evaluation order.",
			handler: s.handleGetRouting},
		{Method: "PUT", Path: "/api/routing", Group: "Routing", Auth: true,
			Summary: "Save the switch-and-list routing.",
			Body:    `{"blockBitTorrent":true,"blockIps":["private"],"blockDomains":["ads.example.com"],"directIps":["1.1.1.1"],"defaultOutbound":"direct"}`,
			Note:    "Addresses accept a CIDR, a bare address, or a named group such as private or bogon.",
			handler: s.handleSaveRouting},
		{Method: "POST", Path: "/api/routing/rules", Group: "Routing", Auth: true,
			Summary: "Add a rule. Rules are evaluated in order and the first match decides.",
			Body:    `{"name":"stream via de","domains":"netflix.com","network":"tcp","outboundTag":"frankfurt"}`,
			Note:    "Criteria: sourceIps, sourcePorts, network, destIps, domains, ports, clients, groups, interfaces. Every one given has to match.",
			handler: s.handleCreateRoutingRule},
		{Method: "PATCH", Path: "/api/routing/rules/{id}", Group: "Routing", Auth: true,
			Summary: "Change a rule.",
			Body:    `{"name":"stream via de","domains":"netflix.com","outboundTag":"frankfurt","enabled":true}`,
			handler: s.handleUpdateRoutingRule},
		{Method: "DELETE", Path: "/api/routing/rules/{id}", Group: "Routing", Auth: true,
			Summary: "Remove a rule.",
			handler: s.handleDeleteRoutingRule},
		{Method: "POST", Path: "/api/routing/rules/order", Group: "Routing", Auth: true,
			Summary: "Set evaluation order. First match wins, so this changes behaviour.",
			Body:    `{"ids":[3,1,2]}`,
			handler: s.handleReorderRoutingRules},
		{Method: "GET", Path: "/api/balancers", Group: "Routing", Auth: true,
			Summary: "List the balancers: tags that spread traffic over several outbounds.",
			handler: s.handleListBalancers},
		{Method: "POST", Path: "/api/balancers", Group: "Routing", Auth: true,
			Summary: "Add a balancer. Strategy is random (a flow to one member, by hash) or leastPing.",
			Body:    `{"tag":"eu","strategy":"random","members":["frankfurt","paris"]}`,
			handler: s.handleCreateBalancer},
		{Method: "PATCH", Path: "/api/balancers/{id}", Group: "Routing", Auth: true,
			Summary: "Change a balancer. Renaming it moves every rule that points at it.",
			Body:    `{"tag":"eu","strategy":"leastPing","members":["frankfurt","paris"],"enabled":true}`,
			handler: s.handleUpdateBalancer},
		{Method: "DELETE", Path: "/api/balancers/{id}", Group: "Routing", Auth: true,
			Summary: "Remove a balancer. Refused while routing rules still point at it.",
			handler: s.handleDeleteBalancer},
		{Method: "POST", Path: "/api/balancers/{id}/override", Group: "Routing", Auth: true,
			Summary: "Pin a balancer to one member, or clear the pin with an empty target.",
			Body:    `{"target":"de-1"}`, handler: s.handleBalancerOverride},
		{Method: "POST", Path: "/api/routing/test", Group: "Routing", Auth: true,
			Summary: "Ask which outbound would carry a connection, and why. Nothing is sent.",
			Body:    `{"target":"netflix.com","port":443,"protocol":"tcp"}`,
			handler: s.handleTestRoute},

		// ── Hosts ──
		{Method: "GET", Path: "/api/hosts", Group: "Hosts", Auth: true,
			Summary: "The public addresses customers are handed, by interface.",
			handler: s.handleListHosts},
		{Method: "POST", Path: "/api/hosts", Group: "Hosts", Auth: true,
			Summary: "Add a public address for an interface.",
			Body:    `{"interfaceId":1,"name":"cdn","address":"edge.example.com","port":443,"priority":10}`,
			Note:    "With no hosts configured an interface keeps using its own endpoint, as before.",
			handler: s.handleCreateHost},
		{Method: "PATCH", Path: "/api/hosts/{id}", Group: "Hosts", Auth: true,
			Summary: "Change a host.",
			Body:    `{"name":"cdn","address":"edge.example.com","port":443,"enabled":true}`,
			handler: s.handleUpdateHost},
		{Method: "DELETE", Path: "/api/hosts/{id}", Group: "Hosts", Auth: true,
			Summary: "Remove a host.",
			handler: s.handleDeleteHost},
		{Method: "POST", Path: "/api/hosts/{id}/check", Group: "Hosts", Auth: true,
			Summary: "Try to reach a host the way a customer would.",
			handler: s.handleCheckHost},
		{Method: "GET", Path: "/api/hosts/groups", Group: "Hosts", Auth: true,
			Summary: "The hosts page: each entry is one name over several addresses and interfaces.",
			handler: s.handleListHostGroups},
		{Method: "POST", Path: "/api/hosts/groups", Group: "Hosts", Auth: true,
			Summary: "Add a host: a name, its addresses, and the interfaces it applies to.",
			Body:    `{"remark":"cdn-front","description":"","interfaceIds":[1,2],"hosts":["cdn.example.com","cdn2.example.com:443"],"port":0,"tags":["EU"],"enabled":true,"excludeFormats":[],"shuffle":false}`,
			Note: "One row is stored per address per interface. A WireGuard customer on those interfaces " +
				"is then handed one config per host, named after it; the interface's own address is no " +
				"longer handed out on its own. Leave the addresses empty for a host that inherits the " +
				"interface's address and only renames it.",
			handler: s.handleCreateHostGroup},
		{Method: "PUT", Path: "/api/hosts/groups/{gid}", Group: "Hosts", Auth: true,
			Summary: "Replace a host with what the form now says.",
			Body:    `{"remark":"cdn-front","interfaceIds":[1],"hosts":["cdn.example.com"],"port":0,"enabled":true}`,
			handler: s.handleUpdateHostGroup},
		{Method: "DELETE", Path: "/api/hosts/groups/{gid}", Group: "Hosts", Auth: true,
			Summary: "Remove a host and every row behind it.",
			handler: s.handleDeleteHostGroup},
		{Method: "POST", Path: "/api/hosts/groups/bulk", Group: "Hosts", Auth: true,
			Summary: "Enable, disable or delete several hosts at once.",
			Body:    `{"action":"disable","groupIds":["a1b2","fallback_3"]}`,
			handler: s.handleBulkHostGroups},
		{Method: "POST", Path: "/api/hosts/groups/reorder", Group: "Hosts", Auth: true,
			Summary: "Set the order hosts are handed out in: the whole list, first first.",
			Body:    `{"groupIds":["a1b2","c3d4"]}`,
			handler: s.handleReorderHostGroups},
		{Method: "GET", Path: "/api/hosts/tags", Group: "Hosts", Auth: true,
			Summary: "Every tag in use on a host.",
			handler: s.handleHostTags},

		{Method: "GET", Path: "/api/security/warnings", Group: "Server", Auth: true,
			Summary: "What an attacker would notice about this installation.",
			Note:    "Read-only. Nothing here changes anything; each warning says where to fix it.",
			handler: s.handleSecurityWarnings},

		// ── Subscriptions ──
		{Method: "GET", Path: "/api/subscription", Group: "Subscriptions", Auth: true,
			Summary: "Whether the subscription service is on, and where it answers.",
			handler: s.handleGetSubSettings},
		{Method: "PUT", Path: "/api/subscription", Group: "Subscriptions", Auth: true,
			Summary: "Turn the subscription service on and choose its path.",
			Body:    `{"enabled":true,"path":"/subscribe/","title":"My VPN","updateHours":12}`,
			Note:    "The path takes effect on the next request; no restart is needed.",
			handler: s.handleSaveSubSettings},
		{Method: "POST", Path: "/api/subscription/preview", Group: "Subscriptions", Auth: true,
			Summary: "A one-time link that shows a template on sample figures.",
			Body:    `{"template":"aurora"}`,
			Note:    "The link is good for a minute and for one opening; the page it shows is made up, not a customer's.",
			handler: s.handleSubPreviewLink},
		{Method: "GET", Path: "/api/clients/{id}/subscription", Group: "Subscriptions", Auth: true,
			Summary: "The link for one customer, creating its token if it has none.",
			handler: s.handleClientSubscription},
		{Method: "POST", Path: "/api/clients/{id}/subscription/rotate", Group: "Subscriptions", Auth: true,
			Summary: "Issue a new link. Every copy of the old one stops working at once.",
			handler: s.handleRotateSubscription},
		{Method: "GET", Path: "/api/clients/{id}/subscription/users", Group: "Subscriptions", Auth: true,
			Summary: "Each user's own link in a plan for several, issuing the ones not issued yet.",
			Note:    "A user's link carries that user's files alone, as a page in a browser and as configurations in an app. The customer's own link still carries every user's.",
			handler: s.handleUserSubscriptions},
		{Method: "POST", Path: "/api/clients/{id}/subscription/users/{user}/rotate", Group: "Subscriptions", Auth: true,
			Summary: "Issue one user a new link. Their old one stops working at once; the customer's and the other users' do not change.",
			handler: s.handleRotateUserSubscription},

		// ── Nodes ──
		{Method: "GET", Path: "/api/nodes", Group: "Nodes", Auth: true,
			Summary: "Every server this panel watches, with what the last probe found.",
			handler: s.handleListNodes},
		{Method: "POST", Path: "/api/nodes", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Register another W-UI panel as a node.",
			Body:    `{"name":"frankfurt","address":"https://vpn2.example.com:2096","token":"wui_…"}`,
			Note:    "The token is issued on that panel, under Settings. It is probed immediately.",
			handler: s.handleCreateNode},
		{Method: "PATCH", Path: "/api/nodes/{id}", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Change a node.", Body: `{"name":"frankfurt","address":"https://…","enabled":true}`,
			Note:    "An empty token leaves the stored one alone.",
			handler: s.handleUpdateNode},
		{Method: "POST", Path: "/api/nodes/{id}/remove", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Remove a server with its tunnels and customers in one step.",
			Body:    `{"alone":"move","moveTo":2,"dryRun":true}`,
			Note: "The rules of removing a tunnel, over all of its tunnels: customers on " +
				"none outside this server are moved to moveTo, on another server, or " +
				"removed. A W-UI node is then told to take down what this panel gave it. " +
				"dryRun says who is affected and changes nothing.",
			handler: s.handleRemoveNode},
		{Method: "DELETE", Path: "/api/nodes/{id}", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Remove a node. Refused while it still carries interfaces.",
			handler: s.handleDeleteNode},
		{Method: "GET", Path: "/api/nodes/{id}/inbound-kinds", Group: "Nodes", Auth: true,
			Summary: "The kinds of inbound a 3x-ui or Pasarguard node can be given, for its version, and which take customers.",
			handler: s.handleNodeInboundKinds},
		{Method: "GET", Path: "/api/nodes/{id}/users", Group: "Nodes", Auth: true, Operator: true,
			Summary: "The users a W-UI, 3x-ui or Pasarguard node has of its own, as customers that can be brought in; those already brought in are marked.",
			handler: s.handleNodeUsers},
		{Method: "POST", Path: "/api/nodes/{id}/users/import", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Bring a W-UI, 3x-ui or Pasarguard node's own users in as customers, keeping their credentials and links.",
			Body:    `{"keys":["alice","bob"]}`,
			Note: "No keys brings in every user not yet brought in. Each user's allowance, usage and expiry come with it and are this panel's from then; its own limits there are cleared. " +
				"From a W-UI node a tunnel comes with every customer on it, made here as it is there, and the node hands it over; every customer brought in is in the answer.",
			handler: s.handleImportNodeUsers},
		{Method: "POST", Path: "/api/xray/keys", Group: "Nodes", Auth: true,
			Summary: "Draw a key for an inbound's form: reality, wireguard, shadowsocks (with method), uuid, mtproto (with domain).",
			Body:    `{"kind":"reality"}`,
			handler: s.handleXrayKeys},
		{Method: "POST", Path: "/api/nodes/{id}/probe", Group: "Nodes", Auth: true,
			Summary: "Ask one node right now instead of waiting for the schedule.",
			handler: s.handleProbeNode},
		{Method: "GET", Path: "/api/operator/tokens", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Your own API tokens; for the owner every operator's, for an admin theirs and their resellers'.",
			Note:    "No secret is kept, so none is listed: only a prefix to tell them apart, when each ends and when it was last used.",
			handler: s.handleListOperatorTokens},
		{Method: "POST", Path: "/api/operator/tokens", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Issue an API token: an admin for themselves or one of their resellers, out of the admin's token capacity; the owner for anyone.",
			Body:    `{"name":"shop","days":90,"forAdminId":0}`,
			Note: "A reseller cannot issue one: 403. Each token issued spends one of the admin's tokens, and revoking it gives nothing back. " +
				"It reaches what its operator does, as they are at each request -- paused, it stops at once -- and never " +
				"an account, the operators, the settings or other tokens. days: absent is 90, 0 is never, at most 365. " +
				"The secret is returned once and stored only as a hash.",
			handler: s.handleIssueOperatorToken},
		{Method: "DELETE", Path: "/api/operator/tokens/{id}", Group: "Authentication", Auth: true, Operator: true,
			Summary: "Revoke an API token: your own, or as the owner anyone's, as an admin your resellers'.",
			handler: s.handleRevokeOperatorToken},
		{Method: "GET", Path: "/api/tokens", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Access tokens issued for machine use.",
			handler: s.handleListTokens},
		{Method: "POST", Path: "/api/tokens", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Issue a token another panel can use against this one.",
			Body:    `{"name":"frankfurt panel"}`,
			Note:    "The secret is returned once and stored only as a hash.",
			handler: s.handleIssueToken},
		{Method: "DELETE", Path: "/api/tokens/{id}", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Revoke a token.", handler: s.handleRevokeToken},
		{Method: "PATCH", Path: "/api/tokens/{id}", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Pause or resume a token without reissuing it.",
			Body:    `{"enabled":false}`, handler: s.handleUpdateToken},

		// ── The server ──
		{Method: "GET", Path: "/api/overview", Group: "Server", Auth: true,
			Summary: "Host telemetry.", handler: s.handleOverview},
		{Method: "GET", Path: "/api/overview/full", Group: "Server", Auth: true,
			Summary: "Telemetry, panel state and inventory in one call.",
			Note:    "One request so the page cannot show three readings from three moments.",
			handler: s.handleFullOverview},
		{Method: "GET", Path: "/api/health", Group: "Server",
			Summary: "Whether the panel is doing its job: 200 with {\"ok\":true}, or 503.",
			Note: "For an uptime checker. Under the panel's own path, and a stranger is told only ok or not; " +
				"someone signed in is also told why.",
			handler: s.handleHealth},
		{Method: "GET", Path: "/api/metrics", Group: "Server", Auth: true,
			Summary: "Tunnels, the loop, usage writes, nodes and backups, in Prometheus's text format.",
			handler: s.handleMetrics},
		{Method: "GET", Path: "/api/system", Group: "Server", Auth: true,
			Summary: "Versions, configuration and whether limits are being enforced.",
			handler: s.handleSystemInfo},
		{Method: "GET", Path: "/api/configs", Group: "Server", Auth: true,
			Summary: "The programs this panel is asking the kernel to run, as text.",
			Note:    "Read-only. The reconciler rewrites these from the database every tick.",
			handler: s.handleGeneratedConfigs},
		{Method: "GET", Path: "/api/logs", Group: "Server", Auth: true,
			Summary: "Recent log lines. Takes limit and level.", handler: s.handleLogs},
		{Method: "GET", Path: "/api/operator/servers", Group: "Server", Auth: true,
			Summary: "The servers you sell on: each one's name, protocol and whether it is up, with how many of your customers are on it and online.",
			Note: "For a reseller or an admin: only the tunnels the owner gave you, and only your own customers counted. " +
				"status is up, off (switched off by the owner) or down (on, but not running).",
			handler: s.handleOperatorServers},
		{Method: "GET", Path: "/api/operator/sharing", Group: "Server", Auth: true,
			Summary: "Your own customers' devices seen from several places at once, by network.",
			Note: "For an admin or a reseller the owner granted the sharing page. Addresses are given as their " +
				"network (a /24, or a /48 for IPv6) with how many were in it, never in full.",
			handler: s.handleOperatorSharing},
		{Method: "GET", Path: "/api/operator/sharing/history", Group: "Server", Auth: true,
			Summary: "The sharing record of your own customers, deleted ones included, newest first. Takes limit.",
			Note:    "As /api/operator/sharing: by network, never the address in full.",
			handler: s.handleOperatorSharingHistory},
		{Method: "GET", Path: "/api/operator/activity", Group: "Server", Auth: true,
			Summary: "What admins and resellers changed: an admin's own and their resellers', a reseller's own, every operator's for the owner. Takes limit.",
			Note: "For an operator the owner granted the activity page. The action as routed and how it ended, never what " +
				"was sent or answered. Kept 90 days. The owner's own changes are in the panel's log.",
			handler: s.handleOperatorActivity},
		{Method: "GET", Path: "/api/problems", Group: "Server", Auth: true,
			Summary: "What is going wrong now, each with a fixed code: the loop, the firewall table, usage not written, a held device not disconnected, nodes unreachable or not counted, tunnels down.",
			Note: "Codes: loop.failed, enforce.failed, usage.notWritten, limit.disconnectFailed, node.unreachable, node.limitPartial, tunnel.down. " +
				"The owner is told what failed (detail); an admin or a reseller only what is about their own customers and the servers they sell on, without the detail.",
			handler: s.handleProblems},
		{Method: "GET", Path: "/api/operator/ledger", Group: "Server", Auth: true,
			Summary: "Your capacity ledger, newest first: every movement of users or tokens -- made, extended, ended, charged, handed down -- with who did it and for which customer or token.",
			Note: "An admin sees their own account's and their resellers', a reseller their own, the owner every account's. " +
				"Takes kind (users or tokens), limit (at most 500) and before (an entry id, to page back). " +
				"The sum of an account's lines is its balance.",
			handler: s.handleOperatorLedger},
		{Method: "GET", Path: "/api/sharing", Group: "Server", Auth: true,
			Summary: "Credentials seen from several places at once.",
			Note:    "Evidence, not proof. Nothing is disconnected automatically.",
			handler: s.handleSharing},
		{Method: "GET", Path: "/api/sharing/history", Group: "Server", Auth: true,
			Summary: "Every time a device was seen in several places at once, or held off for going over its plan.",
			Note:    "Kept after the live report moves on and after the customer is deleted. Takes limit. The time before this release is read back from the server's log once.",
			handler: s.handleSharingHistory},
		{Method: "POST", Path: "/api/sharing/history/import", Group: "Server", Auth: true, Operator: true,
			Summary: "Read the server's log back into the sharing record again.",
			Note:    "For a server whose log could not be read the first time. Nothing is added twice.",
			handler: s.handleSharingImport},

		// ── Settings and backups ──
		{Method: "GET", Path: "/api/settings", Group: "Settings", Auth: true,
			Summary: "Panel settings and the shipped defaults.",
			Note:    "The bot token comes back as a placeholder and is never returned in full.",
			handler: s.handleGetSettings},
		{Method: "PUT", Path: "/api/settings", Group: "Settings", Auth: true, Operator: true,
			Summary: "Save panel settings.",
			Body:    `{"sessionMaxAge":720,"defaultLocale":"en","defaultDeviceLimit":1,"defaultResetCycle":"none"}`,
			Note:    "Sending the token placeholder back leaves the stored token alone.",
			handler: s.handleSaveSettings},
		{Method: "POST", Path: "/api/panel/restart", Group: "Settings", Auth: true, Operator: true,
			Summary: "Restart the panel so saved listen, path and certificate settings apply.",
			Note:    "The process exits and the service manager starts it again; expect a few seconds away.",
			handler: s.handleRestartPanel},
		{Method: "POST", Path: "/api/settings/notify/test", Group: "Settings", Auth: true,
			Summary: "Send one test notification and report what happened.",
			handler: s.handleTestNotification},
		{Method: "POST", Path: "/api/settings/bale/test", Group: "Settings", Auth: true,
			Summary: "Send one test message from the Bale bot and report what happened.",
			Note:    "Uses the saved settings, so save before testing.",
			handler: s.handleTestBale},
		{Method: "POST", Path: "/api/settings/mail/test", Group: "Settings", Auth: true,
			Summary: "Send one test email and report what happened.",
			Note: "Uses the saved settings, so save before testing. A wrong password " +
				"is reported here rather than the night the server has a problem.",
			handler: s.handleTestMail},
		{Method: "GET", Path: "/api/system/history", Group: "Server", Auth: true,
			Summary: "This server's readings over time, at decreasing resolution.",
			Note: "Takes range: 5m, 1h, 6h, 24h, 48h or 7d. Kept across restarts, " +
				"exactly for the last hour and averaged beyond it.",
			handler: s.handleHistory},
		{Method: "POST", Path: "/api/tunnels/restart", Group: "Server", Auth: true,
			Summary: "Reopen every tunnel on this server.",
			Note: "Touches no records: allowances, dates and standing are unchanged, " +
				"and a customer allowed on before is allowed on after.",
			handler: s.handleRestartAll},
		{Method: "POST", Path: "/api/tunnels/stop", Group: "Server", Auth: true,
			Summary: "Switch every tunnel on this server off.",
			Note: "Nobody can connect until they are turned back on, and they stay " +
				"off across a restart. This is a decision about service, not a fault.",
			handler: s.handleStopAll},
		{Method: "POST", Path: "/api/tunnels/start", Group: "Server", Auth: true,
			Summary: "Switch every tunnel that is off back on.",
			handler: s.handleStartAll},
		{Method: "POST", Path: "/api/interfaces/{id}/reset-usage", Group: "Interfaces", Auth: true,
			Summary: "Set the usage of everyone on this tunnel back to zero.",
			Note: "The customers are untouched otherwise. A customer on several tunnels " +
				"has one total, so this clears all of it for them.",
			handler: s.handleResetTunnelUsage},
		{Method: "POST", Path: "/api/interfaces/{id}/clear", Group: "Interfaces", Auth: true,
			Summary: "Take every customer off this tunnel.",
			Note: "What has to happen before a tunnel can be removed. Anyone who would " +
				"be left with no server at all is refused and named.",
			handler: s.handleClearTunnel},
		{Method: "POST", Path: "/api/interfaces/{id}/remove", Group: "Interfaces", Auth: true,
			Summary: "Remove a tunnel with its customers in one step.",
			Body:    `{"alone":"move","moveTo":2,"dryRun":true}`,
			Note: "Customers with another server keep it and only lose this one. Those on " +
				"this tunnel and no other are moved to moveTo (alone \"move\") or removed " +
				"(alone \"delete\"); nobody is left without a server. dryRun says who is " +
				"affected and changes nothing.",
			handler: s.handleRemoveTunnel},
		{Method: "POST", Path: "/api/hosts/bulk", Group: "Hosts", Auth: true,
			Summary: "Enable, disable or delete several addresses at once.",
			Body:    `{"action":"disable","ids":[1,2,3]}`,
			handler: s.handleBulkHosts},
		{Method: "POST", Path: "/api/hosts/reorder", Group: "Hosts", Auth: true,
			Summary: "Set which address a customer is handed first.",
			Body:    `{"ids":[3,1,2]}`,
			Note: "The whole order is sent, not a single move: two requests that each " +
				"nudge one row race into an order neither operator asked for.",
			handler: s.handleReorderHosts},
		{Method: "POST", Path: "/api/interfaces/{id}/clone", Group: "Interfaces", Auth: true,
			Summary: "Make another tunnel with the same settings.",
			Body:    `{"name":"wg1","listenPort":51821,"subnet":"10.67.0.0/16"}`,
			Note: "Its own name, port, subnet and keys. Customers are not copied, and " +
				"an AmneziaWG copy gets a fresh obfuscation profile — sharing one would " +
				"mean both tunnels blocked by the same rule.",
			handler: s.handleCloneInterface},
		{Method: "GET", Path: "/api/system/update", Group: "Server", Auth: true,
			Summary: "What release is available, and whether this build can install one.",
			Note: "A build with no release-signing key cannot install anything, and says " +
				"so here rather than when the button is pressed.",
			handler: s.handleUpdateAvailable},
		{Method: "POST", Path: "/api/system/update", Group: "Server", Auth: true,
			Summary: "Fetch the newest release, check its signature, install it and restart.",
			Note: "Answers 202 at once and installs in the background; follow it at " +
				"/api/system/update/progress. The panel downloads the release itself and " +
				"verifies it against a key built into this binary. Nothing unsigned is ever " +
				"written to disk.",
			handler: s.handleSelfUpdate},
		{Method: "GET", Path: "/api/system/update/progress", Group: "Server", Auth: true,
			Summary: "How far an update has got, and the version running.",
			Note: "stage is downloading, verifying, installing, restarting or failed; empty " +
				"when nothing has been installed since the panel started. A different " +
				"current is the panel back on the new build.",
			handler: s.handleUpdateProgress},
		{Method: "POST", Path: "/api/nodes/{id}/update", Group: "Nodes", Auth: true,
			Summary: "Ask a node to update its own panel.",
			Note: "No binary travels from here: the node fetches the release itself and " +
				"checks the signature, so taking this panel does not mean running code " +
				"of your choosing on every node.",
			handler: s.handleUpgradeNode},
		{Method: "GET", Path: "/api/nodes/mtls/authority", Group: "Nodes", Auth: true,
			Summary: "This panel's node authority, to paste into a node.",
			Note: "The public half only; the key stays here, which is why a certificate " +
				"is worth more than a token. Minted the first time it is asked for.",
			handler: s.handleMTLSIdentity},
		{Method: "POST", Path: "/api/nodes/mtls/trust", Group: "Nodes", Auth: true, Operator: true,
			Summary: "Require the panel managing this one to present a client certificate.",
			Body: `{"caCert":"-----BEGIN CERTIFICATE-----
…"}`,
			Note: "Paste the authority from the managing panel. An empty value turns the " +
				"requirement off and leaves the token as the only check.",
			handler: s.handleSetMTLSTrust},
		{Method: "POST", Path: "/api/nodes/fetch-pin", Group: "Nodes", Auth: true,
			Summary: "Read the certificate fingerprint an address is presenting.",
			Body:    `{"address":"https://vpn2.example.com:2096"}`,
			Note: "Nothing is verified while reading it, so it records whoever answers " +
				"right now. Do it from a network you trust, and check the fingerprint " +
				"against the node itself if you can.",
			handler: s.handleFetchPin},
		// ── Operators ──
		{Method: "GET", Path: "/api/admins", Group: "Operators", Auth: true, Operator: true,
			Summary: "Every operator who can sign in, with their ceiling and how much of it is spent.",
			handler: s.handleListAdmins},
		{Method: "POST", Path: "/api/admins", Group: "Operators", Auth: true, Operator: true,
			Summary: "Add an operator.",
			Body: `{"username":"reza","password":"…","role":"reseller","clientLimit":50,` +
				`"quotaBytes":1099511627776,"expiresAt":"2026-01-01T00:00:00Z","interfaceIds":[1,2]}`,
			Note: "A reseller sees only the customers they create, on the servers named " +
				"here, and is stopped when any of the three ceilings is reached. Their " +
				"customers are filed under a group of the owner's that the reseller is " +
				"never shown. Role \"admin\" is a second pair of hands over every " +
				"customer, with no ceiling and no reach into the machine.",
			handler: s.handleCreateAdmin},
		{Method: "GET", Path: "/api/admins/{id}", Group: "Operators", Auth: true, Operator: true,
			Summary: "One operator.", handler: s.handleGetAdmin},
		{Method: "PATCH", Path: "/api/admins/{id}", Group: "Operators", Auth: true, Operator: true,
			Summary: "Change an operator: their ceiling, their servers, their password, or switch them off.",
			Body:    `{"enabled":false}`,
			Note: "Switching one off stops every customer they hold, at once, without " +
				"touching those customers' own switches -- so switching them back on " +
				"restores the service they had rather than reviving plans that were " +
				"stopped deliberately. A new password ends their open sessions.",
			handler: s.handleUpdateAdmin},
		{Method: "DELETE", Path: "/api/admins/{id}", Group: "Operators", Auth: true, Operator: true,
			Summary: "Remove an operator.",
			Note: "Add ?clients=keep to take their customers over yourself, or " +
				"?clients=delete to remove them too. Refused without one when they " +
				"still hold any, because both answers are expensive to get wrong.",
			handler: s.handleDeleteAdmin},
		{Method: "POST", Path: "/api/admins/bulk", Group: "Operators", Auth: true, Operator: true,
			Summary: "Change a selection of resellers at once.",
			Body:    `{"action":"extend","ids":[2,3],"days":30}`,
			Note: "action is enable, disable, resetUsage, extend (days), setQuota (quotaBytes), " +
				"setClientLimit (clientLimit), addServers or removeServers (interfaceIds), " +
				"or delete (mode: keep or delete). Every reseller goes through the same rules " +
				"as when changed alone; the answer counts the changed and names each failure.",
			handler: s.handleBulkAdmins},
		{Method: "POST", Path: "/api/admins/{id}/reset-usage", Group: "Operators", Auth: true, Operator: true,
			Summary: "Start a reseller's allowance again, for the next month they have paid for.",
			handler: s.handleResetAdminUsage},
		{Method: "POST", Path: "/api/admins/{id}/move", Group: "Operators", Auth: true, Operator: true,
			Summary: "Move a reseller, with all their customers, under another admin. The owner's alone.",
			Body:    `{"to":4,"carryUsage":false,"dryRun":true}`,
			Note: "to is an admin's id, or 0 for directly under the owner. The customers, their " +
				"links and their servers stay as they are. The users the reseller was given are taken " +
				"from the new admin, who must have them free, and go back to the old one (only the " +
				"unspent ones when consumable). A paused admin is refused. carryUsage counts the " +
				"reseller's past traffic to the new admin too. dryRun says what would happen.",
			handler: s.handleMoveAdmin},

		{Method: "GET", Path: "/api/backups", Group: "Settings", Auth: true, Operator: true,
			Summary: "Backups on disk, newest first.", handler: s.handleListBackups},
		{Method: "POST", Path: "/api/backups", Group: "Settings", Auth: true, Operator: true,
			Summary: "Take a backup now.", handler: s.handleCreateBackup},
		{Method: "GET", Path: "/api/backups/{name}", Group: "Settings", Auth: true, Operator: true,
			Summary: "Download an archive.",
			Note:    "It holds every key and credential. Treat it like a password file.",
			handler: s.handleDownloadBackup},
		{Method: "DELETE", Path: "/api/backups/{name}", Group: "Settings", Auth: true, Operator: true,
			Summary: "Delete an archive.", handler: s.handleDeleteBackup},
		{Method: "GET", Path: "/api/backups/password", Group: "Settings", Auth: true, Operator: true,
			Summary: "Whether archives are sealed with a backup password.",
			handler: s.handleBackupPassword},
		{Method: "PUT", Path: "/api/backups/password", Group: "Settings", Auth: true, Operator: true,
			Summary: "Seal every archive from now on with a password, or stop with an empty one.",
			Body:    `{"password":"at least ten characters"}`,
			Note: "Kept on the server, never in the database or a backup. An archive sealed " +
				"with it restores only where the same password is set: write it down.",
			handler: s.handleSetBackupPassword},
		{Method: "POST", Path: "/api/backups/upload", Group: "Settings", Auth: true, Operator: true,
			Summary: "Upload an archive taken on another server.",
			Note: "Sent as multipart/form-data with the archive in a field named " +
				"\"archive\", not as JSON. Checked before it is kept, and not " +
				"restored until you ask.",
			handler: s.handleUploadBackup},
		{Method: "POST", Path: "/api/backups/{name}/restore", Group: "Settings", Auth: true, Operator: true,
			Summary: "Replace everything with the contents of an archive.",
			Note: "The current state is saved first, so this can be undone. " +
				"The panel restarts itself; under systemd it comes straight back.",
			handler: s.handleRestoreBackup},
	}
}

// Who a route is for, worked out from the heading it is documented under.
//
// Derived rather than declared per route on purpose. A hundred and thirty
// routes each carrying a flag is a hundred and thirty chances to leave one
// off, and the one left off is the one that hands a reseller the routing
// table. Here the default is the strictest -- the machine is the owner's --
// and everything a reseller legitimately needs is named, so a new endpoint
// is closed until somebody decides otherwise.
var (
	// operatorGroups are the headings every signed-in operator reaches.
	// What is behind them is narrowed to their own customers by the
	// database itself, so a reseller calling them sees only theirs.
	operatorGroups = map[string]bool{
		"Authentication": true,
		"Customers":      true,
		"Clients":        true,
		"Devices":        true,
		"Groups":         true,
	}

	// operatorRoutes are the few endpoints under an owner's heading that a
	// reseller cannot do their own job without.
	operatorRoutes = map[string]bool{
		// The server picker on the customer form. Narrowed to the tunnels
		// the owner allowed them, in the handler.
		"GET /api/interfaces": true,
		// How many rows a page holds and which calendar dates are shown
		// in. Answered with those alone for anyone but the owner.
		"GET /api/settings": true,
		// The tiles over the customer list -- how many they hold, how many
		// are active, how much traffic they have sold. Counted over their own
		// customers alone. The customer list asks for this in the same breath
		// as the rows, so refusing it left a reseller with the one page they
		// have showing nothing at all.
		"GET /api/overview": true,
		// One customer's subscription link, and reissuing it.
		"GET /api/clients/{id}/subscription":         true,
		"POST /api/clients/{id}/subscription/rotate": true,
		// Each user's own link in their customers' plans, and reissuing one;
		// narrowed to the operator's own customers like the link itself.
		"GET /api/clients/{id}/subscription/users":                true,
		"POST /api/clients/{id}/subscription/users/{user}/rotate": true,
		// Whether the servers they sell on are up, with their own customers
		// counted. Its own view, not the interface list's: nothing on it
		// reaches past the tunnel's name and state.
		"GET /api/operator/servers": true,
		// Their own customers' sharing, by network, when the owner granted
		// them the page (grantForRoute). Their own views, not the owner's
		// report and record, which carry every address in full.
		"GET /api/operator/sharing":         true,
		"GET /api/operator/sharing/history": true,
		// Their own API tokens, signed in only (Operator): a token can
		// neither list, mint nor revoke one.
		"GET /api/operator/tokens":         true,
		"POST /api/operator/tokens":        true,
		"DELETE /api/operator/tokens/{id}": true,
		// What their tree changed, when the owner granted them the page.
		"GET /api/operator/activity": true,
		"GET /api/operator/ledger":   true,
		"GET /api/problems":          true,
	}

	// menuForRoute is the admin page that gates a single route under a
	// heading menuForGroup does not gate. The server status rides on the
	// customer list, so an admin has it with their customers page and not
	// without it.
	menuForRoute = map[string]string{
		"GET /api/operator/servers": model.MenuClients,
	}

	// grantForRoute is a page an admin or a reseller reaches only when the
	// owner ticked it for them (requireGrant). Unlike menuForRoute it holds a
	// reseller to it too.
	grantForRoute = map[string]string{
		"GET /api/operator/sharing":         model.MenuSharing,
		"GET /api/operator/sharing/history": model.MenuSharing,
		"GET /api/operator/activity":        model.MenuActivity,
	}
)

// ownerRoutes are the operator endpoints an admin does not reach even for
// their own resellers.
var ownerRoutes = map[string]bool{
	"POST /api/admins/{id}/move": true,
}

// menuForGroup maps an operator route heading to the admin page that gates
// it, or "" when the heading is not one an admin's menu can hide. An admin
// the owner left without that page is refused these routes (requireMenu);
// the owner and a reseller are not gated this way.
var menuForGroup = map[string]string{
	"Customers": model.MenuClients,
	"Clients":   model.MenuClients,
	"Groups":    model.MenuGroups,
	"Operators": model.MenuResellers,
}

// forOwner reports whether a route is the owner's alone.
func (r Route) forOwner() bool {
	if r.Group == "Operators" {
		return true
	}
	return !operatorGroups[r.Group] && !operatorRoutes[r.Method+" "+r.Path]
}

// register wires the table into a mux.
func (s *Server) register(mux *http.ServeMux) { s.registerRoutes(mux, s.routes()) }

// registerRoutes puts routes behind the gates their table entries ask for.
// Apart from register so a test can put the real gates in front of handlers
// of its own and read off who each route lets in.
func (s *Server) registerRoutes(mux *http.ServeMux, routes []Route) {
	for _, r := range routes {
		h := r.handler
		if r.Group == "Operators" {
			h = s.requireResellerManager(h)
			if ownerRoutes[r.Method+" "+r.Path] {
				h = s.requireAdminManager(h)
			}
		} else if r.forOwner() && (r.Auth || r.Operator) {
			// An open route has nobody signed in to be the owner.
			h = s.requireManager(h)
		}
		// Under the signed-in operator, refuse an admin a page the owner left
		// unchecked. Inside requireAuth (wrapped below), so the admin is known.
		if m := menuForGroup[r.Group]; m != "" {
			h = s.requireMenu(m, h)
		} else if m := menuForRoute[r.Method+" "+r.Path]; m != "" {
			h = s.requireMenu(m, h)
		}
		if m := grantForRoute[r.Method+" "+r.Path]; m != "" {
			h = s.requireGrant(m, h)
		}
		if r.Operator {
			h = s.requireOperator(h)
		} else if r.Group == "Settings" || r.Group == "Operators" {
			// An operator's own token reaches their customers, never the
			// panel's settings or the people who run it.
			h = s.refuseOperatorToken(h)
		}
		if r.Auth || r.Operator {
			// Inside requireAuth, so the line can say who.
			h = s.requireAuth(s.logAction(r.Method, h))
		}
		// The owner's own routes are not on the operators' port at all.
		// Outermost, so the answer is the same 404 signed in or not.
		if r.forOwner() && r.Group != "Operators" && (r.Auth || r.Operator) {
			h = ownerPortOnly(h)
		}
		mux.HandleFunc(r.Method+" "+r.Path, h)
	}
}

// APIGroup is one heading in the documentation.
type APIGroup struct {
	Name   string  `json:"name"`
	Routes []Route `json:"routes"`
}

// handleAPIDocs describes the API from the same table that serves it.
func (s *Server) handleAPIDocs(w http.ResponseWriter, r *http.Request) {
	order := []string{"Authentication", "Customers", "Devices", "Interfaces",
		"Groups", "Operators", "Nodes", "Server", "Settings"}
	rank := map[string]int{}
	for i, g := range order {
		rank[g] = i
	}

	byGroup := map[string][]Route{}
	for _, rt := range s.routes() {
		byGroup[rt.Group] = append(byGroup[rt.Group], rt)
	}

	groups := make([]APIGroup, 0, len(byGroup))
	for name, rs := range byGroup {
		groups = append(groups, APIGroup{Name: name, Routes: rs})
	}
	sort.Slice(groups, func(i, j int) bool {
		ri, oki := rank[groups[i].Name]
		rj, okj := rank[groups[j].Name]
		if oki && okj {
			return ri < rj
		}
		return groups[i].Name < groups[j].Name
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"baseUrl": baseURL(r),
		"groups":  groups,
		"auth": "Send the token from POST /api/auth/login as " +
			"Authorization: Bearer <token> on every other request.",
	})
}

// baseURL reconstructs the address the caller reached this panel on, so the
// examples are ones they can paste rather than ones with a placeholder host.
func baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		host = forwarded
	}
	return scheme + "://" + host
}
