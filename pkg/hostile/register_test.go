package hostile

import (
	"slices"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// registrationShapes registers one command each way ADK's own CLI does.
const registrationShapes = `package cli

import "github.com/spf13/cobra"

func Root() *cobra.Command {
	root := &cobra.Command{Use: "tool"}
	viaVar := newVarCmd()
	root.AddCommand(viaVar, newGroupCmd(), wrap(newWrappedCmd()), newNamed("alpha"), newNamed("beta"), newAliasCmd())
	addHelpers(root)
	return root
}

func newGroupCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "group"}
	inline := &cobra.Command{Use: "inline", RunE: func(*cobra.Command, []string) error { return inlineRun() }}
	cmd.AddCommand(inline)
	return cmd
}

func addHelpers(parent *cobra.Command) {
	helper := newHelperCmd()
	parent.AddCommand(helper)
}

func wrap(c *cobra.Command) *cobra.Command { return c }

func newVarCmd() *cobra.Command     { return &cobra.Command{Use: "var"} }
func newWrappedCmd() *cobra.Command { return &cobra.Command{Use: "wrapped"} }
func newHelperCmd() *cobra.Command  { return &cobra.Command{Use: "helper"} }

func newNamed(name string) *cobra.Command { return &cobra.Command{Use: name + " ID"} }

func newAliasCmd() *cobra.Command        { return newAliasWith(1) }
func newAliasWith(n int) *cobra.Command { return newAliasDeep(n) }
func newAliasDeep(int) *cobra.Command    { return &cobra.Command{Use: "alias"} }

func inlineRun() error { return nil }
`

func shapesGraph(t *testing.T) (*graph, string) {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"go.mod": "module example.com/tool\n\ngo 1.22\n", "internal/cli/root.go": registrationShapes})
	return load(dir), dir
}

// H2: every registration shape yields its command path.
func TestLoad_EveryRegistrationShapeIsACommand(t *testing.T) {
	g, _ := shapesGraph(t)
	got := commandList(g)
	want := []string{"alias", "alpha", "beta", "group", "group inline", "helper", "var", "wrapped"}
	if !slices.Equal(got, want) {
		t.Errorf("command paths = %v, want %v", got, want)
	}
}

// H2: a change inside an inline subcommand, or in a function only it
// calls, touches it, not its parent.
func TestTouched_InlineSubcommandOwnsItsLines(t *testing.T) {
	g, _ := shapesGraph(t)
	for _, marker := range []string{`Use: "inline"`, "func inlineRun()"} {
		line := 0
		for i, l := range strings.Split(registrationShapes, "\n") {
			if strings.Contains(l, marker) {
				line = i + 1
			}
		}
		added := verifygate.Added{Lines: map[string]map[int]bool{"internal/cli/root.go": {line: true}}, Whole: map[string]bool{}}
		cmds, _ := touchedCommands(g, added, []string{"internal/cli/root.go"}, nil)
		var names []string
		for _, c := range cmds {
			names = append(names, c.Name())
		}
		if !slices.Equal(names, []string{"group inline"}) {
			t.Errorf("change at %q touched %v, want [group inline]", marker, names)
		}
	}
}
