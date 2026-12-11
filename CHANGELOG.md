# Changelog

All notable changes to `webappgen`, the module `github.com/standards-lab/webappgen` and the CLI
released from it, are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the module adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). A written project starts its own
changelog; this one records the CLI's.

## [Unreleased]

## [v0.5.0] - 2026-12-11

The written project takes web-foundation v0.6.0 and web-components v0.11.0, whose Settings dialog
gains a Code lines row, and its lock moves past the cross-spawn and minimatch advisories. The
service-app kind copies go-web-sdk-template v0.18.0, so `inject service-app` takes a v0.18.0 copy
and leaves a v0.17.0 one unedited. `mise run currency` runs the workspace's shared currency script
beside one for the pins only webappgen has, and the CLI and the written project take their
toolchain and packages at their latest.

### Added

- The written project's Settings dialog, of either kind, gains a fifth row, Code lines, with wrap
  and scroll, from web-components v0.11.0's `sl-settings`. Like the theme's rows, a choice in it
  applies to the page and is stored at once. On a short screen, wide or 390px, the dialog stays on
  the screen with its header in view while its body scrolls, and nothing scrolls sideways.

### Changed

- `new service-app` copies go-web-sdk-template v0.18.0, with gonew from golang.org/x/tools
  v0.54.0. Both `new service-app` and `inject service-app` anchor their edits on v0.18.0's text,
  whose `[tools]` table and CI check and integration jobs differ from v0.17.0's.
  Migration: `inject service-app` leaves a service copied from v0.17.0 unedited, naming those
  three differences; run webappgen v0.4.0, or bring its tool table and CI jobs to v0.18.0 first.
  A written service's `mise run currency` and `mise run upgrade` need bash 4 or later on macOS:
  v0.18.0's `scripts/currency.sh` uses `mapfile`, which macOS's bash 3.2 lacks. webappgen's own
  `mise run currency` runs the same script, so it needs bash 4 or later on macOS too.
- The written project takes `@standards-lab/web-foundation` v0.6.0 and
  `@standards-lab/web-components` v0.11.0, @types/node 26.6.12, prettier 3.10.2,
  typescript-eslint 8.75.0, vite 8.4.2, and rolldown 1.4.0, the version vite 8.4.2 accepts.
  typescript stays at 6.0.3, held to typescript-eslint's peer range, below 6.1.0.
- The CLI and the written project take Node.js 26.15.0, pnpm 12.29.0, shellcheck 0.12.0, and
  chrome-headless-shell 159.0.8154.59, and the CLI and the service-app kind take air 1.67.5.
- webappgen builds with go-core v0.15.0 and go-cli-sdk v0.5.0 on Go 1.27.5, and takes
  golangci-lint 2.16.0, marathon 0.27.0, and jdx/mise-action v5.6.0 in its workflows.
- `mise run currency` runs the shared `scripts/currency.sh` in its report mode, with a `HOLDS`
  list in `mise.toml`, then `scripts/currency-written.sh`, which reports the template and gonew
  pins and the starter's package pins and layer tags; it fails when either reports a trailing pin
  or fails. webappgen has no `mise run upgrade`: the starter copies the CLI's tool pins, and
  Chrome's checksums are taken by hand. `docs/pins.md` says which pins move together.

### Fixed

- The starter's `pnpm-lock.yaml` takes cross-spawn 7.1.2 and minimatch 11.0.12, which clear the
  advisories published against 7.0.6 and 11.0.9, and drops the second vite, 8.3.8, and its rolldown,
  1.2.19, that web-icons' optional vite peer had pulled in. An OSV query of every package in the
  lock names no advisory.

## [v0.4.0] - 2026-12-01

The written project takes web-foundation v0.5.0 and web-components v0.4.0: its page is exactly the
viewport's height, with `<main>` its scroll region, and the Help and Settings dialogs keep their
headers in view while their bodies scroll. The service-app kind's dev loop builds the client
before `go build` under air alone, and the CLI and the written project take Node.js 26.14.0 and
pnpm 12.25.1.

### Changed

- The written project takes `@standards-lab/web-foundation` v0.5.0 and
  `@standards-lab/web-components` v0.4.0. Its page is exactly the viewport's height, and `<main>`
  is its scroll region in place of the document. The Help and Settings dialogs hold
  `sl-shortcuts` and `sl-settings` in the foundation's `.dialog-body`, so on a short screen the
  dialog stays on it, its header in view, while the body scrolls.
- The service-app kind's dev loop drops `vite build --watch`. Its `.air.toml` runs the client's
  `mise run build` before `go build`, watches the Go, TS, and CSS files of the client's sources and
  the service, and excludes the client's `dist/` and `node_modules/`, so air never restarts on a
  half-written build. `scripts/dev.sh` runs air alone, and `dev` no longer depends on
  `client:build`.
- The CLI and the written project take Node.js 26.14.0 and pnpm 12.25.1, and the written project
  takes globals 17.15.0.
- The `macos` job moves out of CI into its own workflow, `macos.yml`, which runs only on a push to
  main that changes the toolchain and browser pins, the starter's pins and browser tier, or the
  check's scripts and tasks, and by hand. Pull requests run the Linux check alone, so none waits
  on GitHub's macOS runner queue.

## [v0.3.0] - 2026-11-30

The written project takes the agent layout: a person runs one `check`, a file task running the
step scripts in `scripts/check/`, and under `MISE_ENV=agent` an agent also has a `check:<step>`
task for each step. A standalone project's `.claude/settings.json` sets `MISE_ENV=agent` for
Claude Code. The service-app kind moves to go-web-sdk-template v0.17.0, whose check runs the
client as a step of its own. Every starter pin is at its latest, typescript held, and web-tooling
v0.2.1 runs the browser tier on Linux and macOS.

### Added

- `new standalone` writes `.claude/settings.json`, holding only `MISE_ENV=agent` in its `env`, so
  Claude Code's mise loads the agent profile and a person's doesn't. A `service-app` client gets
  none; it inherits the settings at the service's root.
- `mise run currency` reports each starter package pin and layer tag behind its latest, with the
  written project's typescript and rolldown holds.
- webappgen's CI gains a `macos` job on `macos-latest` that installs and runs the full check, so a
  written project's check, its browser tier included, is proven on macOS as well as on Linux.

### Changed

- A project written by `new standalone`, `new service-app`, or `inject service-app` takes the
  agent layout. Its `check` is a file task, `mise-tasks/check`, running the step scripts in
  `scripts/check/` in order (ESLint, Prettier, shellcheck, the source and test type-checks, the
  unit tier, the build, its size, and the browser tier) and stopping at the first failure. Under
  `MISE_ENV=agent`, `mise.agent.toml` adds each step as a `check:<step>` task from
  `.agent/mise-tasks/check/`. The `lint`, `types`, `test:unit`, `size`, and `test:browser` tasks
  and the hidden `preflight` are gone; `build` and `dev` run `scripts/preflight.sh` first.
  `.gitignore` lists `.agent/state/`, and ESLint, Prettier, and the test type-check cover
  `.agent/`. Every file under `mise-tasks/` and `.agent/mise-tasks/` is written executable.
- `new service-app` copies go-web-sdk-template v0.17.0, and both `new service-app` and
  `inject service-app` edit the service as that version has it. The service's `check` runs a new
  client step, `scripts/check/client.sh` (the client's `mise run build`, then its
  `mise run check`), before the template's `scripts/check.sh`, and the agent profile,
  `mise.agent.toml`, gains `check:client`, which runs that step alone. `client:build` stays a
  person's task, which `build`, `integration`, `serve`, and the agent's `test` depend on; `dev`
  runs a new `scripts/dev.sh`. Every task added is a one-line task running a script through
  `bash`, as gonew drops executable bits. The `client:check` task is gone.
- `inject service-app` leaves a service that differs from go-web-sdk-template v0.17.0 unedited.
  When any edit's anchor is missing, or a file it would write exists, it writes nothing, neither
  the client nor any edit; it prints every edit with its file and exits 1. v0.2.x edited each file
  that matched and wrote the client.
- The CI that `new service-app` and `inject service-app` write into the service allows
  unprivileged user namespaces before the check job's `mise run check`, with
  `sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0`.
- Written projects take web-tooling v0.2.1, whose `launch()` chooses by platform. On Linux it runs
  the browser tier's browser in a network namespace of its own, so a link or address change on the
  machine (a Docker bridge, Wi-Fi, a VPN) no longer aborts the browser's requests to the tier's
  loopback servers; the tier there needs `unshare`, `ip`, and unprivileged user namespaces. On
  macOS the browser runs unisolated, in the machine's network, where a network change during a run
  can still abort a page's loads. Other platforms are unsupported. The written README says what
  each platform gets.
- Written projects take web-app-sdk v0.3.0, vite 8.4.0, rolldown 1.3.4, eslint 10.16.0,
  typescript-eslint 8.74.0, @types/node 26.6.11, and chrome-headless-shell 158.0.8127.88.
  typescript stays at 6.0.3, held to typescript-eslint's peer range, below 6.1.0.
- webappgen builds with go-core v0.14.0, pins marathon 0.25.0, and runs jdx/mise-action v5.4.0
  in its workflows, which allow unprivileged user namespaces before they check. Its own tasks take
  the agent layout: `mise run check` is a file task running the step scripts in `scripts/check/`,
  and `MISE_ENV=agent` adds a `check:<step>` task for each and the `vet`, `test`, and `lint`
  gates. Its unit tests sit in each package's `test/`.

### Fixed

- The written project's `test/browser/glyphs.test.ts` no longer throws in its teardown when its
  setup fails before it makes Vite's cache directory.

## [v0.2.1] - 2026-11-23

A patch release: the projects webappgen writes, and its own sources, drop the provenance comments
that named the workspace sources they were copied from; that lineage now lives in the workspace's
references catalog. The written projects' pins are unchanged from v0.2.0: the layers
web-foundation v0.4.0, web-icons v0.1.0, web-components v0.2.0, web-app-sdk v0.1.0, and
web-tooling v0.1.0; pnpm 12.23.0; and, for service-app, go-web-sdk-template v0.16.0 and gonew from
golang.org/x/tools v0.53.0.

### Changed

- Projects written by `new standalone`, `new service-app`, and `inject service-app` carry no
  provenance comments naming workspace sources: not in the starter files, the service-app client
  and its wiring, or the `.air.toml` a new or injected service gets.
- webappgen's own sources carry none either.

## [v0.2.0] - 2026-11-23

The service-app kind: a web client inside a Go web service copied from go-web-sdk-template, which
embeds the client's build and serves it with go-web-sdk's `NewClient`, written into a new service
or installed into an existing one. Its `.air.toml` is adapted from herald (c697566), with a
provenance line.

### Added

- The `inject` group, whose leaves install a kind's web client into an existing project.
- `webappgen new service-app <module> <dir>`, which copies go-web-sdk-template v0.16.0 into a new
  or empty directory as `<module>`, with gonew from golang.org/x/tools v0.53.0 run through
  `go run`, then writes the client into it.
- `webappgen inject service-app <service-dir>`, which writes the client into an existing
  go-web-sdk-template service, under the module its `go.mod` declares.
- Their flags: `--name`, `--title`, `--base`, `--api-base`, `--client-dir`, and `--install`.
- What they write into the service: the client in `--client-dir`, built with a manifest for
  `NewClient`, its page drawn into the shell's empty `<body>`, and its Go package, which embeds the
  build; `internal/app/client.go`, the client's graph nodes and handler, defined and mounted from
  `internal/app/app.go` and `internal/app/server.go`; the service's `mise.toml` tasks,
  `client:build`, which `check`, `test`, `integration`, and `serve` depend on, `client:check`, and
  `dev`, and its air pin; `.air.toml`, air's live reload for `dev`; and `ci.yml` steps that install
  and build the client before the check and integration jobs run.
- Printed edits: a service that differs from go-web-sdk-template where an edit goes keeps that
  file as it is, and `inject` prints each edit left, then the next steps, and exits 1; under `new`,
  a copied template that differs is reported as a bug in the template.
- `--install` for service-app: under `new`, `mise install` and `go mod download` in the service,
  then `mise install` and `mise run install` in the client; under `inject`, the client's two.
- `mise run currency` reports the go-web-sdk-template and gonew pins behind their latest.

### Changed

- The CLI's marathon pin, 0.24.0.
- The pnpm pin, the CLI's and the written project's, 12.23.0.

## [v0.1.0] - 2026-11-23

The first release: the web client CLI, with its first kind of project, `standalone`. Its CLI shape
is copied from go-cli-sdk-template (a4d314c), its starter app from spike-html-apps (2883d78), and
its page's Settings and Help markup from web-components (6052866), with a provenance line on every
copied file; the spike is archived and never a dependency. The module depends on
`github.com/standards-lab/go-core` and `github.com/standards-lab/go-cli-sdk`.

### Added

- `webappgen version`, which prints the release the binary was built from.
- `webappgen new standalone <dir>`, which writes a static web client served on its own, with
  `--name`, `--title`, `--base`, `--api-base`, and `--install`. The written project depends on
  the web client stack's layers by exact release tag (web-foundation v0.4.0, web-icons v0.1.0,
  web-components v0.2.0, web-app-sdk v0.1.0, and web-tooling v0.1.0) and pins its toolchain,
  Node, pnpm, shellcheck, typescript-go, and chrome-headless-shell for linux and macOS on x64 and
  arm64, in `mise.toml`. Its `mise run check` lints, type-checks, runs the unit tier, builds,
  reports the build's size, and runs the browser tier on the build; its `mise run currency`
  reports any pin behind its latest.
- The written page: web-foundation's application page, with Help on the ? key, a dialog listing
  the page's shortcuts, and Settings on the S key, a dialog choosing the color, space, and type
  profiles. A choice applies and is stored at once, and applies before first paint on later
  visits.
- The written project's `README.md`: its tasks, its config, deploying it, and how it is built.
- `--install`, which runs `mise install` and `mise run install` in the written project.
- The release: a pushed `vX.Y.Z` tag on main's merge commit builds the CLI for linux and darwin
  on amd64 and arm64, and publishes `webappgen-vX.Y.Z-<os>-<arch>.tar.gz` archives and their
  `SHA256SUMS` on the GitHub release, so `mise use github:standards-lab/webappgen` installs it.

[Unreleased]: https://github.com/standards-lab/webappgen/compare/v0.5.0...HEAD
[v0.5.0]: https://github.com/standards-lab/webappgen/compare/v0.4.0...v0.5.0
[v0.4.0]: https://github.com/standards-lab/webappgen/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/standards-lab/webappgen/compare/v0.2.1...v0.3.0
[v0.2.1]: https://github.com/standards-lab/webappgen/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/standards-lab/webappgen/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/standards-lab/webappgen/releases/tag/v0.1.0
