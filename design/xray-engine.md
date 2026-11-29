# Design: a native xray engine

Status: proposed. Not implemented. Adds xray (VLESS, VMess, Trojan,
Shadowsocks; Reality, XTLS-Vision, TLS; tcp/ws/grpc/httpupgrade/xhttp) as a
protocol the panel runs itself, alongside WireGuard, OpenVPN, IKEv2,
OpenConnect, L2TP and PPTP.

Today `ProtocolXray` means only an inbound of a *foreign* 3x-ui or Pasarguard
panel added as a node (`internal/database/model/enums.go` — "It is never made
here"). This design is about the panel running its own xray, as a first-class
engine, without giving up what makes the panel what it is: one lightweight
binary and one unified control plane.

## The constraint that decides everything

Two non-negotiables:

- **Lightweight.** The panel binary must not grow a tens-of-megabyte
  dependency tree, and a server that does not use xray must ship nothing
  extra.
- **Unified.** One Interface/Account model, one reconciler, one subscription,
  one enforcement philosophy. xray must feel like every other protocol to the
  operator and to the code above the driver.

These rule out embedding `xray-core` as a Go library: it would bloat the
binary, multiply the dependency and attack surface, and — worst — a panic
inside xray-core would take the whole panel down, breaking the integrity the
pool (`internal/backend/pool.go`) exists to protect.

They are met instead by running xray the way the panel already runs **four of
its six protocols**: as a managed data-plane process the panel drives but does
not live inside. IKEv2 is strongSwan, OpenConnect is ocserv, L2TP/PPTP are
pppd — all marked `ByAgent()` in `enums.go`, all driven by the panel, all
perfectly unified from above. xray is the fifth of that kind, not a new kind.

- **Lightweight** is kept because xray is an optional engine, installed only
  on servers whose operator enables it, exactly as strongSwan and ocserv are
  OS-level dependencies rather than code compiled into the panel. The panel
  binary is byte-for-byte unchanged on a server that does not use it.
- **Unified** is kept because only the *data plane* is the xray process. The
  *control plane* — model, reconciler, API, subscription, enforcement — is
  fully native, and xray reaches it through the same `backend.Backend`
  contract as everything else.
- **Everything of xray** comes for free: because the engine drives real xray,
  every protocol, transport and security mode xray supports is available,
  with no hand-reimplementation to fall behind the ecosystem.

## Where the boundary is today, and the one place xray breaks it

The driver boundary is clean (see `design/protocol-registry.md`):

- `internal/backend/backend.go` — `Backend`: `Protocol`, `Open`, `Sync`,
  `Stats`, `Kick`, `Render`, `Health`, `Close`; plus the optional `Destroyer`
  and `SessionDevicer` interfaces and the remover registry.
- `internal/backend/registry.go` — `Register(protocol, factory)`; linking a
  driver in is what enables the protocol.

Every existing protocol shares one assumption, stated at `backend.go:8` and
`enforce.go:3`: **each account gets an address inside the tunnel subnet, so
byte accounting and quota cutoff live below the driver, in `internal/enforce`,
keyed on that address, enforced by the kernel dropping the packet that crosses
the limit.** The panel is never in the data path.

xray is the first protocol that does not fit this. Its identity is L7 — a
UUID (VLESS/VMess), a password (Trojan/Shadowsocks), keyed by an `email`
string — and traffic terminates inside the userspace xray process. There is no
per-account tunnel address for an nftables rule to match, and cutoff cannot be
a kernel packet drop.

So xray — alone among the protocols — must do its own accounting and its own
cutoff. This is the heart of the design, and the only real departure.

### A metered-driver capability

Add one optional interface, in the same shape as `Destroyer` and
`SessionDevicer`:

```go
// SelfMetered is a driver whose traffic does not pass an nftables counter on
// a tunnel address, so it reports usage and enforces the quota itself. xray's
// userspace proxies are the first and, for now, only case.
type SelfMetered interface {
	// Usage reports cumulative bytes per account since Open, read from the
	// data plane's own stats. The reconciler folds this into the same stored
	// usage and the same client quota as every other protocol, so billing,
	// history and the subscription page are unchanged.
	Usage(ctx context.Context) ([]Usage, error)

	// Quotas tells the driver each account's hard limit and remaining
	// allowance. The driver stops an over-quota account at the data plane
	// (removing its user), and lets it back when renewed. There is no kernel
	// rule, so this is the cutoff.
	Quotas(ctx context.Context, limits []Quota) error
}
```

The reconciler asks `enforce` to program nftables for address-based protocols
as it does today, and for a `SelfMetered` driver calls `Usage`/`Quotas`
instead. `internal/enforce` is **not touched**: it never learns about xray.
The seam is a branch in the reconciler on a capability the driver advertises,
not a change to the kernel layer. Every other protocol is byte-for-byte
unaffected.

The precision trade-off is honest and documented: xray's cutoff is a poll of
its stats, not a packet drop, so an over-quota account can overshoot by one
collection interval's worth of traffic — the very thing `enforce.go:7`
describes the kernel path as fixing. That is inherent to a userspace proxy and
is stated to the operator, not hidden.

## Driving xray

The driver speaks to a local xray over its gRPC command API on the loopback,
never by rewriting the config file and restarting:

- `app/proxyman/command` **HandlerService** — `AlterInbound` with
  `AddUserOperation` / `RemoveUserOperation` adds and removes clients with no
  restart. This is what makes `Sync` idempotent and cheap on every tick, and
  what gives the same "no restart to change the account set" promise WireGuard
  and OpenVPN already make.
- `app/stats/command` **StatsService** — `QueryStats` /
  `GetStats("user>>>"+email+">>>traffic>>>uplink"/"downlink")` is the source
  for `Usage`. The `email` is the account's stable stat key.

The inbound itself (the listener, transport, Reality/TLS) is written once into
the xray config when the interface opens; only clients churn, over gRPC.

xray is supervised like the other agent-run data planes: started on
`Open` for an enabled interface, health-checked by `Health` (a gRPC ping),
and its crash is contained — a dead xray degrades its interface, as a dead
strongSwan degrades IKEv2, and never the panel.

## The data, additively

Nothing is renamed or moved; `TestMigrationsOnlyAdd` holds.

- **Interface.** The inbound's shape — variant (VLESS/VMess/Trojan/SS),
  transport, security (none/TLS/Reality), Reality keys and shortIds,
  serverName/dest, flow, fallbacks, sniffing — goes in the additive
  `Interface.Params` JSON column the protocol-registry design introduces, as
  the xray spec's own shape. No new typed columns.
- **Account.** A device carries a UUID or password and an `email`. These map
  onto the existing `Account.Secret` (the UUID/password) and a derived stable
  `email` (`client-<account id>@<interface>`), with `flow` in the account's
  params if the variant needs it. No new columns if `Secret` and a params blob
  suffice.

## Native xray versus node xray

`ProtocolXray` today is a foreign node's inbound; a native engine must not
collide with it. The two are told apart by origin: a native xray interface is
one the panel created and runs (it has an xray process and a config here); a
node xray inbound is read from another panel and has neither. The model keeps
them separate rather than overloading one tag — a distinct native protocol
value, or an explicit `Origin` on the interface — so the node feature in
`internal/nodes` is untouched and the reconciler knows which ones it drives.

## Render and the subscription

`Render` builds the client's `vless://` / `vmess://` / `trojan://` /
`ss://` URI from the interface's inbound and the account's credentials, and
the subscription page and the W-UI app include it beside every other
protocol's configuration. The URI builders mirror the parsers already in
`internal/egress/outboundparse.go`, written for the egress/chaining feature —
the same link grammar, in the other direction.

## 3x-ui as a reference, not a source

The panel already speaks 3x-ui's HTTP API in `internal/nodes/xuiapi.go` and
knows its config generations in detail. 3x-ui is a good reference for the
*shapes* a correct xray deployment needs — the inbound JSON, how Reality keys
and shortIds are generated, the `email`-keyed stats convention, the client
lifecycle — and nothing more. Per the project's standard, the engine is
written natively in W-UI's style and layering; no code is ported and no
foreign names leak in.

## Compatibility and proof

- The xray engine is **off until an operator enables it.** A server without it
  builds, runs and upgrades identically; the panel binary does not grow.
- The contract golden files (`cmd/wui/testdata/contract/`), the upgrade test
  from every prior release, the route golden file and
  `TestMigrationsOnlyAdd` all pass unchanged on every commit that touches the
  shared layers, or the commit does not go in — the same gate as every other
  protocol.
- xray's own behaviour is tested against a real xray in CI (a process on the
  loopback), in the netns pattern the other data-plane tests already use;
  skipped when the xray binary is absent, as the PostgreSQL tests skip without
  a DSN.

## Order

Each step ships on its own, with the four proofs above green and the CI
upgrade jobs green on Linux.

1. The `SelfMetered` capability and the reconciler branch, with a trivial
   stub driver, proving usage and cutoff flow through billing and history
   with `enforce` untouched.
2. The xray driver: process supervision, the gRPC HandlerService/StatsService
   client, `Open`/`Sync`/`Stats`/`Health`/`Close`. One variant first — VLESS
   + Reality + xhttp, the most used today.
3. `Render` and the subscription/app for that variant; `Interface.Params` for
   the inbound; native-vs-node separation.
4. The remaining variants and transports (VMess, Trojan, Shadowsocks; ws, grpc,
   httpupgrade; plain TLS), each additively.
5. Interface form and client dialogs drawn from the xray spec, the way
   `design/protocol-registry.md` draws the others.
