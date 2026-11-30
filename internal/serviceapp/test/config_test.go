package serviceapp_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/standards-lab/webappgen/internal/serviceapp"
)

var configFiles = []string{
	serviceapp.MiseFile, serviceapp.AgentFile, serviceapp.ClientCheckFile, serviceapp.DevFile, serviceapp.CIFile, serviceapp.AirFile,
}

var wholeFiles = []string{serviceapp.ClientCheckFile, serviceapp.DevFile, serviceapp.AirFile}

func configFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "config", "template"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeConfig(t *testing.T, dir, name, content string) {
	t.Helper()
	file := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func editConfig(t *testing.T, dir, clientDir string) serviceapp.Config {
	t.Helper()
	before := snapshot(t, dir)
	config, err := serviceapp.PlanConfig(dir, clientDir)
	if err != nil {
		t.Fatalf("PlanConfig: %v", err)
	}
	if after := snapshot(t, dir); !maps.Equal(after, before) {
		t.Fatalf("PlanConfig changed the service: %q, want %q", slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before)))
	}
	if !config.Ready() {
		t.Fatalf("Ready = false, want true; Edits = %+v", config.Edits)
	}
	if err := config.Write(); err != nil {
		t.Fatalf("Write: %v", err)
	}
	return config
}

func TestPlanConfig_EditsTheTemplate(t *testing.T) {
	dir := configFixture(t)

	config := editConfig(t, dir, "client")

	var paths []string
	for _, e := range config.Edits {
		paths = append(paths, e.Path)
		if !e.Ready || e.Defined != nil || e.Reason() != "" {
			t.Errorf("%s: Ready = %t, Defined = %q, Reason = %q; want it ready", e.Path, e.Ready, e.Defined, e.Reason())
		}
		for _, in := range e.Inserts {
			if !in.Found {
				t.Errorf("%s: insert at %q isn't marked found", e.Path, in.Anchor)
			}
		}
	}
	if !slices.Equal(paths, configFiles) {
		t.Errorf("paths = %q, want %q", paths, configFiles)
	}
	golden := filepath.Join("testdata", "config", "template.golden")
	for _, name := range configFiles {
		if got, want := readFile(t, dir, name), readFile(t, golden, name); got != want {
			t.Errorf("%s =\n%s\nwant %s:\n%s", name, got, filepath.Join(golden, name), want)
		}
	}
}

func TestPlanConfig_QuotesTheClientDir(t *testing.T) {
	dir := configFixture(t)

	editConfig(t, dir, `web/My "UI"`)

	for name, wants := range map[string][]string{
		serviceapp.MiseFile: {`run = "mise -C 'web/My \"UI\"' run build"`},
		serviceapp.ClientCheckFile: {
			"\nmise -C 'web/My \"UI\"' run build\nmise -C 'web/My \"UI\"' run check\n",
		},
		serviceapp.DevFile: {"\n(mise -C 'web/My \"UI\"' exec -- pnpm exec vite build --watch) &\n"},
		serviceapp.CIFile:  {"          mise -C 'web/My \"UI\"' install\n"},
		serviceapp.AirFile: {
			`exclude_dir = ["tmp", "bin", "web/My \"UI\"/node_modules", "web/My \"UI\"/src", "web/My \"UI\"/test", "web/My \"UI\"/scripts"]`,
		},
	} {
		content := readFile(t, dir, name)
		for _, want := range wants {
			if !strings.Contains(content, want) {
				t.Errorf("%s = %q, want it to hold %q", name, content, want)
			}
		}
	}
}

func TestPlanConfig_LeavesEveryFileWhenOneDiffers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		file    string
		change  func(string) string
		missing []string
		defined []string
		reason  string
	}{
		{
			name: "a task's run differs",
			file: serviceapp.MiseFile,
			change: func(s string) string {
				return strings.Replace(s, `run = "go build -o bin/ ./..."`, `run = "go build ./..."`, 1)
			},
			missing: []string{"[tasks.build]"},
			reason:  "lacks [tasks.build] as go-web-sdk-template has it",
		},
		{
			name: "the check's run differs",
			file: serviceapp.MiseFile,
			change: func(s string) string {
				return strings.Replace(s, `run = "bash scripts/check.sh"`, `run = ["bash scripts/check.sh"]`, 1)
			},
			missing: []string{"[tasks.check]"},
			reason:  "lacks [tasks.check] as go-web-sdk-template has it",
		},
		{
			name: "a task already depends",
			file: serviceapp.MiseFile,
			change: func(s string) string {
				return strings.Replace(s, `run = "go run ./cmd/server"`+"\n", `run = "go run ./cmd/server"`+"\n"+`depends = ["fmt"]`+"\n", 1)
			},
			missing: []string{"[tasks.serve]"},
			reason:  "lacks [tasks.serve] as go-web-sdk-template has it",
		},
		{
			name:    "a tool is bumped",
			file:    serviceapp.MiseFile,
			change:  func(s string) string { return strings.Replace(s, `jq = "1.8.2"`, `jq = "1.8.3"`, 1) },
			missing: []string{"[tools]"},
			reason:  "lacks [tools] as go-web-sdk-template has it",
		},
		{
			name:    "a dev task exists",
			file:    serviceapp.MiseFile,
			change:  func(s string) string { return s + "\n[tasks.dev]\nrun = \"air\"\n" },
			defined: []string{"[tasks.dev]"},
			reason:  "already defines [tasks.dev]",
		},
		{
			name: "the agent's test differs",
			file: serviceapp.AgentFile,
			change: func(s string) string {
				return strings.Replace(s, `run = "bash scripts/check/test.sh"`, `run = "go test ./..."`, 1)
			},
			missing: []string{"[tasks.test]"},
			reason:  "lacks [tasks.test] as go-web-sdk-template has it",
		},
		{
			name:    "a check:client task exists",
			file:    serviceapp.AgentFile,
			change:  func(s string) string { return s + "\n[tasks.\"check:client\"]\nrun = \"true\"\n" },
			defined: []string{`[tasks."check:client"]`},
			reason:  `already defines [tasks."check:client"]`,
		},
		{
			name:    "the agent profile is missing",
			file:    serviceapp.AgentFile,
			missing: []string{"[tasks.test]"},
			reason:  "lacks [tasks.test] as go-web-sdk-template has it",
		},
		{
			name:    "a client step exists",
			file:    serviceapp.ClientCheckFile,
			change:  func(string) string { return "#!/usr/bin/env bash\n" },
			defined: []string{serviceapp.ClientCheckFile},
			reason:  "exists",
		},
		{
			name:    "a dev script exists",
			file:    serviceapp.DevFile,
			change:  func(string) string { return "#!/usr/bin/env bash\n" },
			defined: []string{serviceapp.DevFile},
			reason:  "exists",
		},
		{
			name: "a check job differs",
			file: serviceapp.CIFile,
			change: func(s string) string {
				return strings.Replace(s, "run: mise run check", "run: mise run check --jobs 2", 1)
			},
			missing: []string{"the check job"},
			reason:  "lacks the check job as go-web-sdk-template has it",
		},
		{
			name:    "the workflow is missing",
			file:    serviceapp.CIFile,
			missing: []string{"the check job", "the integration job"},
			reason:  "lacks the check job, the integration job as go-web-sdk-template has it",
		},
		{
			name:    "an .air.toml exists",
			file:    serviceapp.AirFile,
			change:  func(string) string { return "root = \"app\"\n" },
			defined: []string{serviceapp.AirFile},
			reason:  "exists",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := configFixture(t)
			if tc.change == nil {
				if err := os.Remove(filepath.Join(dir, filepath.FromSlash(tc.file))); err != nil {
					t.Fatal(err)
				}
			} else {
				content := ""
				if !slices.Contains(wholeFiles, tc.file) {
					content = readFile(t, dir, tc.file)
				}
				changed := tc.change(content)
				if changed == content {
					t.Fatalf("the change left %s as it was", tc.file)
				}
				writeConfig(t, dir, tc.file, changed)
			}
			before := snapshot(t, dir)

			config, err := serviceapp.PlanConfig(dir, "client")
			if err != nil {
				t.Fatalf("PlanConfig: %v", err)
			}

			if config.Ready() {
				t.Errorf("Ready = true, want false")
			}
			for _, e := range config.Edits {
				if e.Path != tc.file {
					if !e.Ready {
						t.Errorf("%s isn't ready: %s; want it ready", e.Path, e.Reason())
					}
					continue
				}
				if e.Ready {
					t.Fatalf("%s is ready, want it not", e.Path)
				}
				var missing []string
				for _, in := range e.Inserts {
					if !in.Found {
						missing = append(missing, in.Anchor)
					}
				}
				if !slices.Equal(missing, tc.missing) {
					t.Errorf("missing anchors = %q, want %q", missing, tc.missing)
				}
				if !slices.Equal(e.Defined, tc.defined) {
					t.Errorf("Defined = %q, want %q", e.Defined, tc.defined)
				}
				if got := e.Reason(); got != tc.reason {
					t.Errorf("Reason = %q, want %q", got, tc.reason)
				}
			}
			if err := config.Write(); err == nil {
				t.Errorf("Write error = nil, want one")
			}
			if after := snapshot(t, dir); !maps.Equal(after, before) {
				t.Errorf("the service changed: %q, want %q", slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before)))
			}
		})
	}
}

func TestPlanConfig_InsertsCarryTheirCode(t *testing.T) {
	dir := configFixture(t)
	writeConfig(t, dir, serviceapp.MiseFile, "")

	config, err := serviceapp.PlanConfig(dir, "client")
	if err != nil {
		t.Fatalf("PlanConfig: %v", err)
	}

	var got []string
	for _, in := range config.Edits[0].Inserts {
		got = append(got, in.Anchor+": "+strings.SplitN(in.Code, "\n", 2)[0])
	}
	want := []string{
		"[tools]: " + serviceapp.AirTool,
		`[tasks.check]: description = "Build the web client in client and run its own check (scripts/check/client.sh), ` +
			`then build, vet, format, fix, tidy, test the unit tier, and lint every module, vetting, fixing, and linting the ` +
			`integration suite too, then run lint-context and lint-references at the project root and, when the project is ` +
			`nested, at the git top level, running the step scripts under scripts/check/ through bash; writes only the client's dist/"`,
		`[tasks.build]: depends = ["client:build"]`,
		`[tasks.integration]: depends = ["client:build"]`,
		`[tasks.serve]: depends = ["client:build"]`,
		`: [tasks."client:build"]`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("inserts =\n%q\nwant\n%q", got, want)
	}
}
