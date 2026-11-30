package serviceapp

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/standards-lab/go-cli-sdk"
)

// InjectCommand returns the service-app leaf under inject, `inject
// service-app <service-dir>`, which installs the web client into an
// existing go-web-sdk-template service, with [Command]'s flags. Its Args
// and Validate refuse, as usage errors that name the fix, a missing or
// extra argument, a service-dir that isn't a directory, holds no go.mod,
// or whose go.mod declares no module, a --base [standalone.ParseBase]
// refuses, a --client-dir [ParseClientDir] refuses or that exists in the
// service, and a service [CheckWire] refuses; an unknown flag is the
// dispatcher's usage error. Every refusal comes before anything is
// written. It declares no graph nodes, so it builds nothing and reads no
// configuration.
//
// A valid run plans every edit before it writes anything: the client in
// the --client-dir, as [Command] writes it, its wiring with [PlanWire],
// under the module go.mod declares, and the service's configuration with
// [PlanConfig]. When every edit is ready it writes them all, prints the
// next steps, the client's mise install and mise run install, run in its
// directory with mise -C, and the service's mise run check, and exits 0;
// with --install, it runs the client's two steps itself first, as
// [Command] runs its install steps, and prints the step left. Otherwise
// the service differs from the pinned template: it writes nothing, neither
// the client nor any edit, prints that it left the service unedited and
// every edit, each with its file, its anchor, whether the anchor was found
// or the file exists or already defines what the edit adds, and the code
// or text to insert or write, and exits 1, naming each difference; with
// --install, it runs nothing.
func InjectCommand(version string) *cli.Command {
	var o options
	cmd := &cli.Command{
		Name:     "service-app",
		Summary:  "Install a web client into the Go web service in service-dir, copied from go-web-sdk-template",
		Synopsis: "<service-dir>",
		Args:     serviceDirArgs,
		Validate: func(inv *cli.Invocation) error {
			return o.validateService(inv.Args[0])
		},
		Run: func(ctx context.Context, inv *cli.Invocation) error {
			wiring, config, err := o.writeClient(version)
			if err != nil {
				return err
			}
			if wiring.Ready() && config.Ready() {
				return o.installThenWriteNextSteps(ctx, inv, false)
			}
			if err := writeLeft(inv.Stdout, wiring, config); err != nil {
				return err
			}
			var left []string
			if missing := missingAnchors(wiring); len(missing) > 0 {
				left = append(left, "the service lacks "+strings.Join(missing, ", ")+", where the client is wired in")
			}
			for _, e := range config.Edits {
				if !e.Ready {
					left = append(left, e.Path+" "+e.Reason())
				}
			}
			_, version, _ := strings.Cut(TemplatePin, "@")
			return fmt.Errorf("%s: left the service unedited: bring each to go-web-sdk-template %s, then run webappgen inject service-app again",
				strings.Join(left, "; "), version)
		},
	}
	o.define(cmd, "then run mise install and mise run install in the client")
	return cmd
}

func serviceDirArgs(args []string) error {
	switch {
	case len(args) == 0 || args[0] == "":
		return cli.Usagef("missing the service directory: give one, as in 'webappgen inject service-app my-service'")
	case len(args) > 1:
		return cli.Usagef("takes a service directory, got %d arguments: quote a path that holds spaces", len(args))
	}
	return nil
}

func (o *options) validateService(dir string) error {
	info, err := os.Stat(dir)
	switch {
	case err != nil:
		return fmt.Errorf("%w: give the directory of a Go web service", err)
	case !info.IsDir():
		return fmt.Errorf("%s isn't a directory: give the directory of a Go web service", dir)
	}
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s has no go.mod: give the root of a Go module, such as a service copied from go-web-sdk-template", dir)
	}
	if err != nil {
		return err
	}
	if o.module = modulePath(gomod); o.module == "" {
		return fmt.Errorf("%s declares no module: give the root of a Go module, its go.mod beginning with a module directive",
			filepath.Join(dir, "go.mod"))
	}
	if err := o.parse(dir); err != nil {
		return err
	}
	client := filepath.Join(dir, filepath.FromSlash(o.clientDir))
	if _, err := os.Lstat(client); err == nil {
		return fmt.Errorf("--client-dir %q: %s exists: give another --client-dir, or remove it", o.clientDir, client)
	}
	return CheckWire(dir)
}

func modulePath(gomod []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(gomod))
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), "//")
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module")
		if !ok || rest == "" || rest[0] != ' ' && rest[0] != '\t' && rest[0] != '"' {
			continue
		}
		rest = strings.TrimSpace(rest)
		if unquoted, err := strconv.Unquote(rest); err == nil {
			return unquoted
		}
		return rest
	}
	return ""
}

var placements = map[string]string{
	AnchorImports: "add these imports to it",
	AnchorNodes:   "add these fields at the end of it",
	AnchorNew:     "insert this call before it",
	AnchorRouter:  "insert this call before it",
}

func writeLeft(w io.Writer, wiring Wiring, config Config) error {
	var b strings.Builder
	_, version, _ := strings.Cut(TemplatePin, "@")
	fmt.Fprintf(&b, "Left the service unedited: it differs from go-web-sdk-template %s. "+
		"These are the edits inject service-app makes to its files, besides writing the client and %s:\n", version, wiring.Client)
	for _, e := range wiring.Edits {
		writeEdit(&b, e.Path+", at "+e.Anchor+" ("+found(e.Found)+")", placements[e.Anchor], e.Code)
	}
	for _, e := range config.Edits {
		var state []string
		for _, d := range e.Defined {
			if d == e.Path {
				state = append(state, "exists")
			} else {
				state = append(state, "already defines "+d)
			}
		}
		for _, in := range e.Inserts {
			where := e.Path
			switch {
			case in.Anchor != "":
				where += ", at " + in.Anchor + " (" + found(in.Found) + ")"
			case len(state) > 0:
				where += " (" + strings.Join(state, ", ") + ")"
			}
			writeEdit(&b, where, in.Placement, in.Code)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func found(ok bool) string {
	if ok {
		return "found"
	}
	return "missing"
}

func writeEdit(b *strings.Builder, where, placement, code string) {
	fmt.Fprintf(b, "\n%s: %s\n", where, placement)
	for line := range strings.SplitSeq(code, "\n") {
		if line == "" {
			b.WriteString("\n")
			continue
		}
		fmt.Fprintf(b, "\t%s\n", line)
	}
}
