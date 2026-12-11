# webappgen context

webappgen is the web client CLI, a Go command on go-cli-sdk: `webappgen new <kind>` writes a
client project for one kind of app on the stack, and `webappgen inject <kind>` installs a client
into an existing project, from files embedded in its binary. It writes two kinds: `standalone`, a
static app, and `service-app`, a client inside a new or an existing go-web-sdk-template service,
served by go-web-sdk's `NewClient` (v0.2.0). Each written project takes the agent layout (v0.3.0):
a person's `check`, a file task running the step scripts in `scripts/check/`, and, under
`MISE_ENV=agent`, a `check:<step>` task for each step from `mise.agent.toml`.

It is the root Go module `github.com/standards-lab/webappgen`, released by a plain `vX.Y.Z` tag
as binaries for Linux and macOS; its first release is v0.1.0. Its goals live in the coordinator's
roadmap (`standards-lab/roadmap/index.toml`, v1.client.stack), and its strategy is
`standards-lab/context/web-client.md`. [README.md](../README.md) documents the flags, the written
project's tasks, deployment, and the contributor workflow.

## Capability map

- **CLI** (built): [`internal/app`](../internal/app/): `version`, `new` with one leaf per kind
  of app, and `inject` with one leaf per kind it installs. Usage errors name the fix.
- **Standalone kind** (built): [`internal/standalone`](../internal/standalone/): `new standalone
  <dir>` writes the starter, then the standalone kind's own files over it (`index.html`,
  `vite.config.ts`, `public/config.json`, and `.claude/settings.json`, which sets `MISE_ENV=agent`
  for Claude Code). `--install` then runs `mise install` and `mise run install` in the project.
  Its goldens, in `test/testdata/`, are the starter's `README.md` and `mise.toml` templates as the
  kind writes them for `my-app`, byte for byte.
- **Service-app kind** (built): [`internal/serviceapp`](../internal/serviceapp/): `new service-app
  <module> <dir>` copies go-web-sdk-template v0.18.0 with gonew, and `inject service-app
  <service-dir>` takes an existing copy; each writes the client, its Go package,
  `internal/app/client.go`, `scripts/check/client.sh`, `scripts/dev.sh`, and `.air.toml`, and edits
  the service's wiring, `mise.toml`, `mise.agent.toml`, and CI. `inject` leaves a service that
  differs from the template unedited and prints every edit. The service's `check` runs the client's
  step first, and the agent profile's `check:client` runs it alone. `--install` runs the install
  steps. [docs/service-app.md](../docs/service-app.md) details what is written.
- **The written project** (built): [`internal/starter/files`](../internal/starter/files/), the
  starter every kind writes before its own files, on the layers by exact tag with a committed
  lockfile. With the standalone kind's files it is the foundation's application page with Help
  and Settings, a home and a not-found view, a config reader, and a check with unit and browser
  tiers. Its `mise-tasks/check` runs the step scripts in `scripts/check/`, and `mise.agent.toml`
  adds each step as a `check:<step>` task from `.agent/mise-tasks/check/`. Its
  [`README.md`](../internal/starter/files/README.md.tmpl) documents its tasks and how it is built.
- **The full proof** (built): [`integration`](../integration/): the root `mise run install`
  fills `.cache/pnpm-store` and the module cache, and the integration tier, offline, writes each
  kind with `--install` and runs the written project's check; for the service app it also builds,
  tests, and starts the service, then fetches the shell, an asset, and a deep link.
- **The repository's own tasks** (built): [`mise-tasks/check`](../mise-tasks/check) runs the
  step scripts in [`scripts/check/`](../scripts/check/), and [`mise.agent.toml`](../mise.agent.toml)
  adds a `check:<step>` task for each and the Go step's `vet`, `test`, and `lint` gates from
  `.agent/mise-tasks/`. `mise run currency` runs the shared `scripts/currency.sh` in its report
  mode, then `scripts/currency-written.sh` for the service-app kind's pins and the starter's
  package pins and layer tags; there is no `mise run upgrade`. Unit tests sit in each package's
  `test/`.
- **Release** (built): [`release.yml`](../.github/workflows/release.yml): a tag on main
  triggers the workflow, which runs `scripts/pack.sh` to build four archives and `SHA256SUMS`,
  attaches them to a draft release, then publishes it.

## Provenance

webappgen's lineage is in the workspace's
[references catalog](https://github.com/standards-lab/org/blob/main/references.md).
