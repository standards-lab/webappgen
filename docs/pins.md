# Pins and currency

How webappgen's pins move, and what `mise run currency` reports. [README.md](../README.md) has
the contributor workflow.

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

## Currency

`mise run currency` reads the network, writes nothing, and fails when either of its scripts
reports a trailing pin or fails:

- `scripts/currency.sh`, the script the Go Elemental repositories share, byte for byte, in its
  `report` mode: the mise tools, the go directive, any toolchain line, the direct requirements,
  and the workflows' action pins. A pin named in the `HOLDS` list in `mise.toml`'s `[env]`, one
  `<item> <pin>: <reason>` line each, is reported with its reason and doesn't fail currency.
- `scripts/currency-written.sh`: what the CLI writes. It checks the service-app kind's template
  and gonew pins against their modules' latest, and the starter's package pins and layer tags with
  the starter's own `scripts/currency.sh`, in a project it writes to a scratch directory, which
  holds typescript to typescript-eslint's peer range and rolldown to vite's.

There is no `mise run upgrade`. The shared script's `upgrade` mode would bump the root
`mise.toml` alone, but the starter copies the CLI's tool pins, and Chrome's checksums are taken by
hand, so each bump is made in every file above at once.
