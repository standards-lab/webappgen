// Package serviceapp is the service-app kind of project: a Go web service
// copied from go-web-sdk-template, with a web client written into it.
// [Command] is its leaf under new, with the kind's flags, the checks that
// refuse its input before anything is written, the copy of the template,
// made by gonew through go run, and the writing of the client, the starter
// with [Files] laid over it, rendered with [Values]. [TemplatePin] and
// [ToolsPin] are the versions it copies and copies with; [CheckModule] is
// the check of the written service's module path, [ParseClientDir] of the
// directory the client is written into, and [PackageName] names the
// client's Go package. [InjectCommand] is its leaf under inject, which
// writes the client into an existing service, with the same flags, the
// same writing of the client, and the same wiring. [PlanWire] plans the
// client's wiring into the service's composition root: the client file,
// and its edits at the template's anchors; [CheckWire] refuses a service
// PlanWire would refuse. [PlanConfig] plans the edits of the service's
// mise.toml, agent profile, and CI workflow, each ready only when the file
// holds the pinned template's text where the edit goes, so its check,
// tasks, and CI build the client, and the writes of the check's client
// step, the dev loop's script, and its .air.toml, never over one that
// exists. Both leaves write the client and every edit only when every
// edit is ready, and write nothing otherwise. Both leaves' --install runs
// their install steps with [project.Install].
package serviceapp
