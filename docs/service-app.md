# The service-app kind

What `webappgen new service-app` and `webappgen inject service-app` write into a Go web service
copied from [go-web-sdk-template](https://github.com/standards-lab/go-web-sdk-template), and what
they print when the service differs from it. [README.md](../README.md) has the commands and their
flags.

## What is written

- **The client**, in `--client-dir`: the starter, as the standalone kind writes it, with a Vite
  build that writes a manifest for go-web-sdk's `NewClient`, a page module that draws the
  application page into the shell's empty `<body>`, and a Go package beside it that embeds the
  build, `dist/`, and exports it with the entry and render-blocking modules `NewClient` names. Its
  browser tier serves the build behind the shell `NewClient` renders, so its check needs no Go. Its
  own `README.md` documents its tasks and deployment.
- **`internal/app/client.go`**: the client's graph nodes, `NewClient` over the client's build
  with the base, title, and API base as constants, and the mount of its handler under the base.
  `internal/app/app.go` and `internal/app/server.go` gain the calls that define and mount it.
- **`mise.toml`**: the air pin, a `check` that runs `scripts/check/client.sh` before the
  template's `scripts/check.sh`, and two tasks. `client:build` runs the client's `mise run build`,
  and `build`, `integration`, and `serve` depend on it. `dev`, after `client:build`, runs
  `scripts/dev.sh`.
- **`mise.agent.toml`**: the agent profile's `check:client`, which runs `scripts/check/client.sh`,
  and its `test` depends on `client:build`.
- **`scripts/check/client.sh`**: the check's client step, the client's `mise run build` and then
  its own `mise run check`.
- **`scripts/dev.sh`**: the dev loop, the client's `vite build --watch` beside air.
- **`.air.toml`**: air's live reload of the service for `dev`, rebuilding and restarting it on
  each Go, JS, and CSS change.
- **`.github/workflows/ci.yml`**: steps in the check and integration jobs that install the
  client's tools and packages and build it before they check or test, and a step in the check job
  that allows unprivileged user namespaces, which the client's browser tier runs its browser in.

Each task the service gains is a one-line task that runs a script through `bash`, as gonew drops
the scripts' executable bits.

## Install steps

`--install` runs, in order, from the service's root, each named on stderr:

| Step | `new` | `inject` |
|------|-------|----------|
| `mise install` | yes | no |
| `go mod download` | yes | no |
| `mise -C <client-dir> install` | yes | yes |
| `mise -C <client-dir> run install` | yes | yes |

A program missing from `PATH` or a step that fails exits nonzero naming the step and the steps
left, and what was written stays. Without `--install`, the next steps list these steps; with it,
only `mise run check` is left, after `git init` under `new`.

## Printed edits

An edit to an existing file is made only when the file holds what go-web-sdk-template has at every
place the edit goes: for the Go wiring, the import declaration, the `Nodes` struct, the
`defineServer` call in `New`, and `newRouter`'s return; for `mise.toml`, `mise.agent.toml`, and
the CI workflow, each table or job the edit changes. `mise.toml` must also define neither
`client:build` nor `dev`, and `mise.agent.toml` no `check:client`; `scripts/check/client.sh`,
`scripts/dev.sh`, and `.air.toml` are each written only when it doesn't exist. Other differences
don't block an edit.

Every edit is planned before anything is written: the client, `internal/app/client.go`, the Go
wiring, the configuration edits, the two scripts, and `.air.toml`. Only when every edit's
conditions hold is anything written; otherwise the service is left unedited, with no file added or
changed.

Under `new`, a copied template that fails these conditions is a bug in it, and the run exits
nonzero naming the template's version. Under `inject`, a service that fails any of them is left
unedited, and the run says so and prints every edit, each with its file, its anchor and whether it
was found, or whether the file exists or already defines what the edit adds, and the text to insert
or write. It exits 1 naming each difference; `--install` then runs nothing. Bring each difference
to the template, then run `inject` again.

## Deploying

Build the client, then the service: the client's `mise run build` writes `dist/`, and the
service's Go build embeds it through the client's Go package, so the binary carries the client.
The Go package compiles only once `dist/` is built; `dist/` is never committed. The service serves
the client under `--base`, answering the shell for any path under it that isn't a built file, so a
deep link or a reload reaches the client's router, and writes the client's config into the shell,
so there is no `config.json` to replace.
