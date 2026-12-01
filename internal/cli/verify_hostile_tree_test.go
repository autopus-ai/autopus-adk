package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"

	"github.com/insajin/autopus-adk/pkg/hostile"
)

// The hostile scenarios find commands by reading the source; this
// compares what they find with the CLI's real command tree, so a
// registration shape they cannot read shows up here instead of silently
// never being run.
func TestHostileCommandDetection_MatchesTheRealTree(t *testing.T) {
	var real []string
	var walk func(c *cobra.Command, path []string)
	walk = func(c *cobra.Command, path []string) {
		for _, k := range c.Commands() {
			p := append(slices.Clone(path), k.Name())
			if name := strings.Join(p, " "); k.Name() != "help" && k.Name() != "completion" {
				real = append(real, name)
				walk(k, p)
			}
		}
	}
	walk(NewRootCmd(), nil)
	detected := hostile.CommandPaths("../..")

	// Use computed from a bool at run time (on/off) cannot be read.
	allowedMissing := []string{"quality review off", "quality review on"}
	for _, name := range real {
		if !slices.Contains(detected, name) && !slices.Contains(allowedMissing, name) {
			t.Errorf("command %q exists but the hostile scenarios do not find it", name)
		}
	}
	for _, name := range detected {
		assert.Contains(t, real, name, "the hostile scenarios found a command that does not exist")
	}
	assert.Greater(t, len(detected), 300, "positive control: the tree is read at all")
}
