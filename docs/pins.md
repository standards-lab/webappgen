# Pins and currency

This page says which of webappgen's pins move together, how a bump is made, and what
`mise run currency` reports. [README.md](../README.md) has the contributor workflow.

## Pins that move together

The root `mise.toml` pins every tool the starter's `internal/starter/files/mise.toml.tmpl` pins,
each entry as the starter writes it, and air as the service-app kind's `mise.toml` edit pins it
(`AirTool` in `internal/serviceapp/config.go`); a unit test holds them equal. The standalone
kind's golden, `internal/standalone/test/testdata/mise.toml.golden`, is the starter's
`mise.toml` as written. Bump a shared tool in every one of these files at once; bumping
chrome-headless-shell also takes each platform's sha256 and size from its download, by hand. A
changed starter package regenerates `internal/starter/files/pnpm-lock.yaml` with the pinned pnpm.

The service-app kind's pins, `TemplatePin` and `ToolsPin` in `internal/serviceapp/serviceapp.go`,
name the go-web-sdk-template version the kind copies and edits. Its configuration edits are
anchored on that version's text, in `internal/serviceapp/config.go`, so moving the template moves
the anchors, the fixtures in `internal/serviceapp/test/testdata/config/`, and their goldens with
it.

## What `mise run currency` reports

`mise run currency` reads the network, writes nothing, and fails when either of its scripts
reports a trailing pin or fails:

- `scripts/currency.sh`, which the Go Elemental repositories share byte for byte, runs in its
  `report` mode. It reports the mise tools, the go directive, any toolchain line, the direct
  requirements, and the workflows' action pins. A pin named in the `HOLDS` list in `mise.toml`'s
  `[env]`, one `<item> <pin>: <reason>` line each, is reported with its reason and doesn't fail
  currency.
- `scripts/currency-written.sh` reports the pins of what the CLI writes. It checks the service-app
  kind's template and gonew pins against their modules' latest. It checks the starter's package
  pins and layer tags by running the starter's own `scripts/currency.sh` in a project it writes to
  a scratch directory; that script holds typescript to typescript-eslint's peer range and rolldown
  to vite's.

webappgen has no `mise run upgrade`, because each bump is made in every file above at once. The
shared script's `upgrade` mode would bump the root `mise.toml` alone, but the starter copies the
CLI's tool pins, and Chrome's checksums are taken by hand.
