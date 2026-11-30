//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/go-core/process"

	"github.com/standards-lab/webappgen/integration"
	"github.com/standards-lab/webappgen/internal/project/projecttest"
)

const checkTimeout = 5 * time.Minute

func TestNewStandalone_InstallWithoutMise(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-app")

	res := integration.RunEnv(t, []string{"PATH=" + t.TempDir()}, "new", "standalone", dir, "--install")

	if res.Code != process.ExitFailure {
		t.Errorf("code = %d, want %d; stderr = %q", res.Code, process.ExitFailure, res.Stderr)
	}
	want := "webappgen new standalone: mise install: mise isn't on PATH: install mise (https://mise.jdx.dev), " +
		"then run mise install and mise run install in " + dir + "\n"
	if res.Stderr != want {
		t.Errorf("stderr = %q, want %q", res.Stderr, want)
	}
	if res.Stdout != "" {
		t.Errorf("stdout = %q, want empty", res.Stdout)
	}
	if got := integration.Tree(t, dir); !slices.Equal(got, written) {
		t.Errorf("tree = %q, want the written project, %q", got, written)
	}
}

func offline(t *testing.T) []string {
	t.Helper()
	store := projecttest.File(t, ".cache/pnpm-store")
	return []string{"MISE_OFFLINE=1", "pnpm_config_offline=true", "pnpm_config_store_dir=" + store}
}

func TestNewStandalone_InstallThenCheck(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "x")
	env := offline(t)

	res := integration.RunEnv(t, env, "new", "standalone", dir, "--install", "--base", "/app/")

	if res.Code != process.ExitOK {
		t.Fatalf("code = %d, want %d; stderr = %q", res.Code, process.ExitOK, res.Stderr)
	}
	if want := "Next steps:\n  cd " + dir + "\n  mise run check\n"; res.Stdout != want {
		t.Errorf("stdout = %q, want %q", res.Stdout, want)
	}
	for _, step := range []string{"mise install", "mise run install"} {
		if want := "Running " + step + " in " + dir + "\n"; !strings.Contains(res.Stderr, want) {
			t.Errorf("stderr = %q, want it to name %q", res.Stderr, want)
		}
	}
	for _, layer := range []string{"web-foundation", "web-icons", "web-components", "web-app-sdk", "web-tooling"} {
		if _, err := os.Stat(filepath.Join(dir, "node_modules", "@standards-lab", layer, "package.json")); err != nil {
			t.Errorf("--install didn't install @standards-lab/%s: %v", layer, err)
		}
	}

	if got := read(t, dir, ".claude/settings.json"); got != agentSettings {
		t.Errorf(".claude/settings.json = %q, want %q", got, agentSettings)
	}

	ctx, cancel := context.WithTimeout(t.Context(), checkTimeout)
	defer cancel()
	out := runIn(ctx, t, dir, env, "mise", "run", "check")
	t.Logf("$ mise run check\n%s", out)
	wantAgentProfile(ctx, t, dir, env)
}

const agentSettings = "{\n  \"env\": {\n    \"MISE_ENV\": \"agent\"\n  }\n}\n"

var checkSteps = []string{
	"check:browser", "check:eslint", "check:format", "check:shell",
	"check:size", "check:types-src", "check:types-test", "check:unit",
}

func wantAgentProfile(ctx context.Context, t *testing.T, dir string, env []string, inherited ...string) {
	t.Helper()
	if got := checkTasks(ctx, t, dir, env); got != nil {
		t.Errorf("mise tasks without MISE_ENV lists %q, want no check:<step>", got)
	}
	agent := append(slices.Clone(env), "MISE_ENV=agent")
	got := slices.DeleteFunc(checkTasks(ctx, t, dir, agent), func(name string) bool { return slices.Contains(inherited, name) })
	if !slices.Equal(got, checkSteps) {
		t.Errorf("mise tasks under MISE_ENV=agent lists %q, want %q", got, checkSteps)
	}
	out := runIn(ctx, t, dir, agent, "mise", "run", "check:eslint")
	t.Logf("$ MISE_ENV=agent mise run check:eslint\n%s", out)
}

func checkTasks(ctx context.Context, t *testing.T, dir string, env []string) []string {
	t.Helper()
	var tasks []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(runIn(ctx, t, dir, env, "mise", "tasks", "ls", "--hidden", "--json")), &tasks); err != nil {
		t.Fatalf("mise tasks ls --hidden --json in %s: %v", dir, err)
	}
	var names []string
	for _, task := range tasks {
		if strings.HasPrefix(task.Name, "check:") {
			names = append(names, task.Name)
		}
	}
	slices.Sort(names)
	return names
}
