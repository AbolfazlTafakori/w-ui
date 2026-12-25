---
description: "How to build W-UI from source, run it locally, run the same tests CI runs, translate it, and send a change."
---

# Contributing

W-UI is open source, and changes are welcome: code, translations and documentation. This page shows how to build the panel from source, run it on your own machine, run the tests CI runs, and send your change as a pull request. For how the code is laid out, read [Architecture](/development/architecture) first.

## What you need

- Git.
- Go, at the version named in `go.mod` (the `go` and `toolchain` lines).
- Node.js 22 or later, for the web interface and the documentation.
- Linux to run the tunnels and enforcement for real. The panel itself builds and runs on any system.

## Build

The web interface is embedded into the binary, so build it first:

```bash
git clone https://github.com/AbolfazlTafakori/w-ui
cd w-ui/web && npm ci && npx vite build && cd ..
CGO_ENABLED=0 go build -o wui ./cmd/wui
```

A binary built without the web interface logs `frontend placeholder embedded; run npm run build in web/ and rebuild`.

To build for a Linux server from another system:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o wui-linux-amd64 ./cmd/wui
```

Use `GOARCH=arm64` for an arm64 server. A build made this way carries no release-signing key, so its **Update** button refuses to update; `w-ui update` on the server still works.

## Run locally

```bash
WUI_DATA_DIR=./data WUI_LISTEN=127.0.0.1:2096 ./wui
```

On first start with an empty database the log prints `created first admin account; this password is shown once`. Note the password.

On a machine without nftables the panel runs with enforcement reported as unavailable: every page works, and limits are recorded but not applied.

For the web interface with hot reload, run `npm run dev` in `web/`. It proxies `/api` to the binary on `127.0.0.1:2096`.

## Test

Run what CI runs before you send a change:

```bash
gofmt -l cmd internal tools        # must print nothing
go vet ./...
go test ./...
bash scripts/coverage-floor.sh
bash scripts/test-install-questions.sh install.sh
bash scripts/test-install-output.sh install.sh
cd web && npm run lint && npm test
```

CI also runs `staticcheck`, `govulncheck`, `go test -race -short`, the tests against PostgreSQL, a clean install on eight distributions, upgrades from earlier releases, and panel-and-node compatibility across releases. See [Release checklist](/development/release-checklist) for the whole list.

Some tests compare against golden files (the API route table, model JSON, whole API responses). If your change is meant to alter them, rerun the test with `-update` and review the diff; never regenerate a golden file just to make a failing test pass.

## Send a change

1. Fork the repository and create a branch.
2. Make one change per pull request, with tests for new behaviour.
3. Open a pull request against `main` saying what changed, why, and how you tested it.
4. Write the commit message in the style of the log: a sentence about what the change does for the operator.
5. CI must pass before review.

## Translate

The panel's text is in `internal/i18n/locales/`: `en.json` is the source, and `fa.json`, `ru.json`, `tr.json` and `zh.json` are the translations. Add or fix a key in the same place in each file.

## Documentation

This site is `docs/`, built with VitePress: English at the root, Persian under `fa/`. To preview it:

```bash
cd docs && npm ci && npm run dev
```

Every page exists in English, Persian, Russian, Turkish and Chinese and is listed in the sidebar in `docs/.vitepress/config.mjs`. A Go test fails when a page is missing in one of the languages or absent from the sidebar, and when a development page names a file that does not exist. Run `npm run build` in `docs/` before you send a change.
