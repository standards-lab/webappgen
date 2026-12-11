//go:build integration

package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/standards-lab/go-core/process"
	"github.com/standards-lab/go-core/process/processtest"

	"github.com/standards-lab/webappgen/integration"
	"github.com/standards-lab/webappgen/internal/project/projecttest"
	"github.com/standards-lab/webappgen/internal/serviceapp"
)

func TestInjectServiceApp_Help(t *testing.T) {
	res := integration.Run(t, "inject", "service-app", "--help")

	if res.Code != process.ExitUsage {
		t.Errorf("code = %d, want %d; stderr = %q", res.Code, process.ExitUsage, res.Stderr)
	}
	for _, want := range []string{
		"webappgen inject service-app [flags] <service-dir>",
		"--name name",
		"--title title",
		"--base path", "(default /)",
		"--api-base URL", "(default /api/)",
		"--client-dir path", "(default client)",
		"--install", "then run mise install and mise run install in the client",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("stdout = %q, want it to hold %q", res.Stdout, want)
		}
	}
}

func fixtureService(t *testing.T, dir string) {
	t.Helper()
	if err := os.CopyFS(dir, os.DirFS(projecttest.File(t, "internal/serviceapp/test/testdata/wire/template"))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/demo\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInjectServiceApp_UsageErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  []string
		setup func(t *testing.T, dir string)
		want  string
	}{
		{
			name: "missing dir",
			args: nil,
			want: "missing the service directory: give one, as in 'webappgen inject service-app my-service'",
		},
		{
			name: "two arguments",
			args: []string{"{dir}", "other"},
			want: "takes a service directory, got 2 arguments: quote a path that holds spaces",
		},
		{
			name:  "dir missing",
			args:  []string{"{dir}"},
			setup: func(t *testing.T, dir string) { must(t, os.RemoveAll(dir)) },
			want:  "stat {dir}: no such file or directory: give the directory of a Go web service",
		},
		{
			name: "dir is a file",
			args: []string{"{dir}"},
			setup: func(t *testing.T, dir string) {
				must(t, os.RemoveAll(dir))
				must(t, os.WriteFile(dir, []byte("kept\n"), 0o644))
			},
			want: "{dir} isn't a directory: give the directory of a Go web service",
		},
		{
			name:  "no go.mod",
			args:  []string{"{dir}"},
			setup: func(t *testing.T, dir string) { must(t, os.Remove(filepath.Join(dir, "go.mod"))) },
			want:  "{dir} has no go.mod: give the root of a Go module, such as a service copied from go-web-sdk-template",
		},
		{
			name: "go.mod declares no module",
			args: []string{"{dir}"},
			setup: func(t *testing.T, dir string) {
				must(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("go 1.27\n"), 0o644))
			},
			want: "{dir}/go.mod declares no module: give the root of a Go module, its go.mod beginning with a module directive",
		},
		{
			name:  "client dir exists",
			args:  []string{"{dir}"},
			setup: func(t *testing.T, dir string) { must(t, os.Mkdir(filepath.Join(dir, "client"), 0o755)) },
			want:  `--client-dir "client": {dir}/client exists: give another --client-dir, or remove it`,
		},
		{
			name:  "nested client dir exists",
			args:  []string{"{dir}", "--client-dir", "web/ui"},
			setup: func(t *testing.T, dir string) { must(t, os.MkdirAll(filepath.Join(dir, "web", "ui"), 0o755)) },
			want:  `--client-dir "web/ui": {dir}/web/ui exists: give another --client-dir, or remove it`,
		},
		{
			name: "client file exists",
			args: []string{"{dir}"},
			setup: func(t *testing.T, dir string) {
				must(t, os.WriteFile(filepath.Join(dir, "internal", "app", "client.go"), []byte("package app\n"), 0o644))
			},
			want: "internal/app/client.go exists: remove it, or wire the client by hand",
		},
		{
			name: "declares a client identifier",
			args: []string{"{dir}"},
			setup: func(t *testing.T, dir string) {
				must(t, os.WriteFile(filepath.Join(dir, "internal", "app", "dist.go"), []byte("package app\n\nfunc newDist() {}\n"), 0o644))
			},
			want: "internal/app already declares newDist, which client.go declares: rename it",
		},
		{
			name:  "no composition root",
			args:  []string{"{dir}"},
			setup: func(t *testing.T, dir string) { must(t, os.RemoveAll(filepath.Join(dir, "internal"))) },
			want: "internal/app: open {dir}/internal/app: no such file or directory: " +
				"wire the client into a service copied from go-web-sdk-template",
		},
		{
			name: "unknown flag",
			args: []string{"{dir}", "--watch"},
			want: "flag provided but not defined: -watch",
		},
		{
			name: "base not absolute",
			args: []string{"{dir}", "--base", "app/"},
			want: `--base "app/" doesn't begin with "/": give an absolute path, such as /app/`,
		},
		{
			name: "client dir above the root",
			args: []string{"--client-dir", "../client", "{dir}"},
			want: `--client-dir "../client" reaches above the service's root: give a directory inside it, such as client`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my-service")
			fixtureService(t, dir)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			before := snapshot(t, filepath.Dir(dir))
			args := []string{"inject", "service-app"}
			for _, arg := range tc.args {
				args = append(args, strings.ReplaceAll(arg, "{dir}", dir))
			}

			res := integration.Run(t, args...)

			if res.Code != process.ExitUsage {
				t.Errorf("code = %d, want %d; stderr = %q", res.Code, process.ExitUsage, res.Stderr)
			}
			want := "webappgen inject service-app: " + strings.ReplaceAll(tc.want, "{dir}", dir) + "\n" +
				"Usage: webappgen inject service-app [flags] <service-dir>\n" +
				"Run 'webappgen inject service-app --help' for details.\n"
			if res.Stderr != want {
				t.Errorf("stderr = %q, want %q", res.Stderr, want)
			}
			if res.Stdout != "" {
				t.Errorf("stdout = %q, want empty", res.Stdout)
			}
			if after := snapshot(t, filepath.Dir(dir)); !slices.Equal(after, before) {
				t.Errorf("tree after = %q, want it as before, %q", after, before)
			}
		})
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func snapshot(t *testing.T, root string) []string {
	t.Helper()
	var entries []string
	for _, name := range integration.Tree(t, root) {
		p := filepath.Join(root, filepath.FromSlash(name))
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.IsDir() {
			entries = append(entries, name+"/")
			continue
		}
		entries = append(entries, name+"="+read(t, root, name))
	}
	return entries
}

func copyTemplate(t *testing.T, env []string, dir string) {
	t.Helper()
	tools, version, _ := strings.Cut(serviceapp.ToolsPin, "@")
	runIn(t.Context(), t, filepath.Dir(dir), env, "go", "run", tools+"/cmd/gonew@"+version, serviceapp.TemplatePin, "example.com/demo", dir)
}

func TestInjectServiceApp_WiresATemplateService(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-service")
	env := append(goOffline(t), offline(t)...)
	copyTemplate(t, env, dir)

	res := integration.RunEnv(t, env, "inject", "service-app", dir, "--title", "Demo", "--install")

	if res.Code != process.ExitOK {
		t.Fatalf("code = %d, want %d; stderr = %q", res.Code, process.ExitOK, res.Stderr)
	}
	want := "Next steps:\n  cd " + dir + "\n  mise run check\n"
	if res.Stdout != want {
		t.Errorf("stdout = %q, want %q", res.Stdout, want)
	}
	first := "Running mise -C client install in " + dir
	if !strings.HasPrefix(res.Stderr, first+"\n") {
		t.Errorf("stderr = %q, want it to begin with %q", res.Stderr, first)
	}
	wantSteps(t, res.Stderr, dir, first, "mise -C client run install")
	if strings.Contains(res.Stderr, "Running mise install") || strings.Contains(res.Stderr, "Running go mod download") {
		t.Errorf("stderr = %q, want only the client's steps run", res.Stderr)
	}
	client := filepath.Join(dir, "client")
	installed := func(name string) bool { return name == "node_modules" || strings.HasPrefix(name, "node_modules/") }
	if got := slices.DeleteFunc(integration.Tree(t, client), installed); !slices.Equal(got, writtenClient) {
		t.Errorf("client tree, node_modules aside = %q, want %q", got, writtenClient)
	}
	if _, err := os.Stat(filepath.Join(client, "node_modules", "@standards-lab", "web-app-sdk", "package.json")); err != nil {
		t.Errorf("--install didn't install @standards-lab/web-app-sdk: %v", err)
	}
	if got, want := read(t, client, "package.json"), `"name": "my-service",`; !strings.Contains(got, want) {
		t.Errorf("package.json = %q, want it to hold %q", got, want)
	}
	if got, want := read(t, dir, "internal/app/client.go"), `"example.com/demo/client"`; !strings.Contains(got, want) {
		t.Errorf("internal/app/client.go = %q, want it to import %s", got, want)
	}

	ctx, cancel := context.WithTimeout(t.Context(), checkTimeout)
	defer cancel()
	testService(ctx, t, dir, client, env)
	runIn(ctx, t, dir, env, "go", "vet", "./...")

	origin := serve(ctx, t, dir, env)
	shell := wantShell(t, origin, "/", "/api/")
	wantAsset(t, origin, "/", shell)
	if !strings.Contains(shell, "<title>Demo</title>") {
		t.Errorf("GET / = %q, want the title Demo", shell)
	}
}

var leftHeader = "Left the service unedited: it differs from go-web-sdk-template " + templateVersion() + ". " +
	"These are the edits inject service-app makes to its files, besides writing the client and internal/app/client.go:\n"

func templateVersion() string {
	_, version, _ := strings.Cut(serviceapp.TemplatePin, "@")
	return version
}

func leftErr(reasons string) string {
	return "webappgen inject service-app: " + reasons + ": left the service unedited: " +
		"bring each to go-web-sdk-template " + templateVersion() + ", then run webappgen inject service-app again\n"
}

func change(t *testing.T, dir, name, old, new string) {
	t.Helper()
	src := read(t, dir, name)
	if !strings.Contains(src, old) {
		t.Fatalf("%s = %q, want it to hold %s", name, src, old)
	}
	must(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(strings.ReplaceAll(src, old, new)), 0o644))
}

func wantUnedited(t *testing.T, dir string, before []string, res processtest.Result) {
	t.Helper()
	if res.Code != process.ExitFailure {
		t.Fatalf("code = %d, want %d; stderr = %q", res.Code, process.ExitFailure, res.Stderr)
	}
	if after := snapshot(t, dir); !slices.Equal(after, before) {
		t.Errorf("service tree after = %q, want it byte for byte as before, %q", after, before)
	}
	if !strings.HasPrefix(res.Stdout, leftHeader) {
		t.Errorf("stdout = %q, want it to begin with %q", res.Stdout, leftHeader)
	}
	if strings.Contains(res.Stdout, "Next steps:") {
		t.Errorf("stdout = %q, want no next steps", res.Stdout)
	}
}

func TestInjectServiceApp_LeavesTheServiceOnADifferentRoot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-service")
	copyTemplate(t, goOffline(t), dir)
	change(t, dir, "internal/app/server.go", "return router, nil", "return router, check(router)")
	before := snapshot(t, dir)

	res := integration.Run(t, "inject", "service-app", dir, "--client-dir", "web/ui", "--install")

	wantUnedited(t, dir, before, res)
	if want := leftErr("the service lacks " + serviceapp.AnchorRouter + ", where the client is wired in"); res.Stderr != want {
		t.Errorf("stderr = %q, want %q", res.Stderr, want)
	}
	want := leftHeader +
		"\ninternal/app/app.go, at " + serviceapp.AnchorImports + " (found): add these imports to it\n" +
		"\t\"io/fs\"\n\t\"net/http\"\n" +
		"\ninternal/app/app.go, at " + serviceapp.AnchorNodes + " (found): add these fields at the end of it\n" +
		"\tDist *graph.Node[fs.FS]\n\tClient *graph.Node[http.Handler]\n" +
		"\ninternal/app/app.go, at " + serviceapp.AnchorNew + " (found): insert this call before it\n" +
		"\tdefineClient(a.graph, &a.nodes)\n" +
		"\ninternal/app/server.go, at " + serviceapp.AnchorRouter + " (missing): insert this call before it\n" +
		"\tmountClient(router, s, n)\n" +
		"\nmise.toml, at [tools] (found): add this pin at its start\n\t" + serviceapp.AirTool + "\n"
	if !strings.HasPrefix(res.Stdout, want) {
		t.Errorf("stdout =\n%s\nwant it to begin\n%s", res.Stdout, want)
	}
	if want := "\tmise -C web/ui run build\n"; !strings.Contains(res.Stdout, want) {
		t.Errorf("stdout =\n%s\nwant it to hold %q", res.Stdout, want)
	}
}

func TestInjectServiceApp_LeavesADifferingServiceUnedited(t *testing.T) {
	template := filepath.Join(t.TempDir(), "template")
	copyTemplate(t, goOffline(t), template)
	for _, tc := range []struct {
		name   string
		setup  func(t *testing.T, dir string)
		reason string
		wants  []string
	}{
		{
			name: "an anchor missing in mise.toml only",
			setup: func(t *testing.T, dir string) {
				change(t, dir, "mise.toml", `description = "Run the service locally"`, `description = "Run the service here"`)
			},
			reason: "mise.toml lacks [tasks.serve] as go-web-sdk-template has it",
			wants: []string{
				"\ninternal/app/server.go, at " + serviceapp.AnchorRouter + " (found): insert this call before it\n",
				"\nmise.toml, at [tasks.integration] (found): add this line after its header\n\tdepends = [\"client:build\"]\n" +
					"\nmise.toml, at [tasks.serve] (missing): add this line after its header\n\tdepends = [\"client:build\"]\n" +
					"\nmise.toml: append these tables to it\n\t[tasks.\"client:build\"]\n",
				"\nmise.agent.toml, at [tasks.test] (found): add this line after its header\n\tdepends = [\"client:build\"]\n" +
					"\nmise.agent.toml: append this table to it\n\t[tasks.\"check:client\"]\n",
				"\nscripts/check/client.sh: write it with this text\n\t#!/usr/bin/env bash\n",
				"\nscripts/dev.sh: write it with this text\n\t#!/usr/bin/env bash\n",
				"\n.github/workflows/ci.yml, at the check job (found): insert these steps before its mise run check step\n",
				"\n.air.toml: write it with this text\n\t# The service's live reload under air, which mise run dev runs.\n",
			},
		},
		{
			name: "an anchor missing in mise.agent.toml only",
			setup: func(t *testing.T, dir string) {
				change(t, dir, "mise.agent.toml", `run = "bash scripts/check/test.sh"`, `run = "go test ./..."`)
			},
			reason: "mise.agent.toml lacks [tasks.test] as go-web-sdk-template has it",
			wants: []string{
				"\nmise.toml, at [tasks.serve] (found): add this line after its header\n\tdepends = [\"client:build\"]\n",
				"\nmise.agent.toml, at [tasks.test] (missing): add this line after its header\n\tdepends = [\"client:build\"]\n" +
					"\nmise.agent.toml: append this table to it\n\t[tasks.\"check:client\"]\n" +
					"\tdescription = \"Run the check's client step, the web client's build and then its own check, in client\"\n" +
					"\trun = \"bash scripts/check/client.sh\"\n",
			},
		},
		{
			name: "a v0.17.0 copy",
			setup: func(t *testing.T, dir string) {
				v017 := projecttest.File(t, "internal/serviceapp/test/testdata/config/template-v0.17.0")
				for _, name := range []string{"mise.toml", ".github/workflows/ci.yml"} {
					old := read(t, v017, name)
					must(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(old), 0o644))
				}
			},
			reason: "mise.toml lacks [tools] as go-web-sdk-template has it; " +
				".github/workflows/ci.yml lacks the check job, the integration job as go-web-sdk-template has it",
			wants: []string{
				"\ninternal/app/app.go, at " + serviceapp.AnchorImports + " (found): add these imports to it\n",
				"\ninternal/app/server.go, at " + serviceapp.AnchorRouter + " (found): insert this call before it\n",
				"\nmise.toml, at [tools] (missing): add this pin at its start\n\t" + serviceapp.AirTool + "\n",
				"\nmise.toml, at [tasks.check] (found): replace its description and run with these lines\n",
				"\nmise.toml, at [tasks.serve] (found): add this line after its header\n",
				"\nmise.agent.toml, at [tasks.test] (found): add this line after its header\n",
				"\nscripts/check/client.sh: write it with this text\n",
				"\nscripts/dev.sh: write it with this text\n",
				"\n.github/workflows/ci.yml, at the check job (missing): insert these steps before its mise run check step\n",
				"\n.github/workflows/ci.yml, at the integration job (missing): insert these steps before its go test -tags integration step\n",
				"\n.air.toml: write it with this text\n",
			},
		},
		{
			name: "the dev script exists",
			setup: func(t *testing.T, dir string) {
				must(t, os.WriteFile(filepath.Join(dir, "scripts", "dev.sh"), []byte("#!/usr/bin/env bash\nair\n"), 0o644))
			},
			reason: "scripts/dev.sh exists",
			wants: []string{
				"\nscripts/check/client.sh: write it with this text\n",
				"\nscripts/dev.sh (exists): write it with this text\n\t#!/usr/bin/env bash\n",
			},
		},
		{
			name: "several files differ",
			setup: func(t *testing.T, dir string) {
				change(t, dir, "mise.toml", `jq = "1.8.2"`, `jq = "1.8.3"`)
				change(t, dir, "mise.toml", "[tasks.build]\n", "[tasks.build]\n# kept\n")
				must(t, os.WriteFile(filepath.Join(dir, "mise.toml"), []byte(read(t, dir, "mise.toml")+"\n[tasks.dev]\nrun = \"air\"\n"), 0o644))
				change(t, dir, ".github/workflows/ci.yml", "jdx/mise-action@v5.6.0", "jdx/mise-action@v5.5.0")
				must(t, os.MkdirAll(filepath.Join(dir, "scripts", "check"), 0o755))
				must(t, os.WriteFile(filepath.Join(dir, "scripts", "check", "client.sh"), []byte("#!/usr/bin/env bash\n"), 0o644))
				must(t, os.WriteFile(filepath.Join(dir, ".air.toml"), []byte("root = \".\"\n"), 0o644))
			},
			reason: "mise.toml lacks [tools], [tasks.build] as go-web-sdk-template has it, and already defines [tasks.dev]; " +
				"scripts/check/client.sh exists; " +
				".github/workflows/ci.yml lacks the check job, the integration job as go-web-sdk-template has it; " +
				".air.toml exists",
			wants: []string{
				"\nmise.toml, at [tools] (missing): add this pin at its start\n\t" + serviceapp.AirTool + "\n",
				"\nmise.toml, at [tasks.build] (missing): add this line after its header\n",
				"\nmise.toml (already defines [tasks.dev]): append these tables to it\n",
				"\nscripts/check/client.sh (exists): write it with this text\n",
				"\n.github/workflows/ci.yml, at the check job (missing): insert these steps before its mise run check step\n",
				"\n.github/workflows/ci.yml, at the integration job (missing): insert these steps before its go test -tags integration step\n",
				"\n.air.toml (exists): write it with this text\n",
				"\tclean_on_exit = true\n",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my-service")
			must(t, os.CopyFS(dir, os.DirFS(template)))
			tc.setup(t, dir)
			before := snapshot(t, dir)

			res := integration.Run(t, "inject", "service-app", dir, "--install")

			wantUnedited(t, dir, before, res)
			if want := leftErr(tc.reason); res.Stderr != want {
				t.Errorf("stderr = %q, want %q", res.Stderr, want)
			}
			for _, want := range tc.wants {
				if !strings.Contains(res.Stdout, want) {
					t.Errorf("stdout =\n%s\nwant it to hold\n%s", res.Stdout, want)
				}
			}
		})
	}
}
