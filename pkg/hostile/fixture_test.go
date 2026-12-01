package hostile

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// fakeCobra stands in for github.com/spf13/cobra through a replace
// directive, so the fixture CLI builds offline. It keeps the parts the
// detector reads (Command{Use}, AddCommand, Flags().BoolVar) and a minimal
// dispatcher: words select subcommands, --help prints usage, other flags
// set bools.
const fakeCobra = `package cobra

import (
	"fmt"
	"os"
	"strings"
)

type FlagSet struct{ bools map[string]*bool }

func (f *FlagSet) BoolVar(p *bool, name string, value bool, usage string) {
	if f.bools == nil {
		f.bools = map[string]*bool{}
	}
	*p = value
	f.bools[name] = p
}

type Command struct {
	Use   string
	Short string
	RunE  func(cmd *Command, args []string) error
	kids  []*Command
	flags FlagSet
}

func (c *Command) AddCommand(cs ...*Command) { c.kids = append(c.kids, cs...) }
func (c *Command) Flags() *FlagSet          { return &c.flags }

func (c *Command) Execute() error {
	cur, args := c, os.Args[1:]
	for len(args) > 0 {
		next := (*Command)(nil)
		for _, k := range cur.kids {
			if strings.Fields(k.Use)[0] == args[0] {
				next = k
			}
		}
		if next == nil {
			break
		}
		cur, args = next, args[1:]
	}
	var rest []string
	for _, a := range args {
		if a == "--help" {
			fmt.Println("Usage: " + cur.Use + "\n" + cur.Short)
			return nil
		}
		if p, ok := cur.flags.bools[strings.TrimPrefix(a, "--")]; ok {
			*p = true
			continue
		}
		rest = append(rest, a)
	}
	if cur.RunE == nil {
		return nil
	}
	if err := cur.RunE(cur, rest); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	return nil
}
`

const fixtureMain = `package main

import "example.com/tool/internal/cli"

func main() { _ = cli.Root().Execute() }
`

const fixtureRoot = `package cli

import "github.com/spf13/cobra"

func Root() *cobra.Command {
	root := &cobra.Command{Use: "tool"}
	root.AddCommand(newStatusCmd(), newGreetCmd(), newWriteCmd(), newNetCmd(), newSleepCmd())
	return root
}
`

// status reports whether the checkout is shallow: a shallow clone differs.
const fixtureStatus = `package cli

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	var dry bool
	cmd := &cobra.Command{Use: "status", Short: "Show the checkout state", RunE: func(*cobra.Command, []string) error {
		fmt.Println(shallowState())
		return nil
	}}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "Read only")
	return cmd
}

func shallowState() string {
	out, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output()
	return "shallow: " + strings.TrimSpace(string(out))
}
`

// greet prints its working directory: only normalization makes it the
// same in every scenario.
const fixtureGreet = `package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func newGreetCmd() *cobra.Command {
	var dry bool
	cmd := &cobra.Command{Use: "greet", Short: "Say hello", RunE: func(*cobra.Command, []string) error {
		wd, _ := os.Getwd()
		fmt.Println("hello from " + wd)
		return nil
	}}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "Read only")
	return cmd
}
`

// write ignores its --dry-run and writes into the working directory and
// HOME, as a careless command does.
const fixtureWrite = `package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func newWriteCmd() *cobra.Command {
	var dry bool
	cmd := &cobra.Command{Use: "write", Short: "Write state", RunE: func(*cobra.Command, []string) error {
		home, _ := os.UserHomeDir()
		_ = os.WriteFile("written.txt", []byte("x"), 0o644)
		_ = os.WriteFile(filepath.Join(home, ".toolstate"), []byte("x"), 0o644)
		fmt.Println("wrote")
		return nil
	}}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "Promises not to write")
	return cmd
}
`

// net dials the address it is given.
const fixtureNet = `package cli

import (
	"fmt"
	"net"
	"time"

	"github.com/spf13/cobra"
)

func newNetCmd() *cobra.Command {
	return &cobra.Command{Use: "net", Short: "Dial", RunE: func(_ *cobra.Command, args []string) error {
		c, err := net.DialTimeout("tcp", args[0], 3*time.Second)
		if err != nil {
			fmt.Println("dial failed")
			return nil
		}
		_ = c.Close()
		fmt.Println("dial ok")
		return nil
	}}
}
`

// sleep records its pid in the file it is given and sleeps.
const fixtureSleep = `package cli

import (
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

func newSleepCmd() *cobra.Command {
	return &cobra.Command{Use: "sleep", Short: "Sleep", RunE: func(_ *cobra.Command, args []string) error {
		_ = os.WriteFile(args[0], []byte(strconv.Itoa(os.Getpid())), 0o644)
		time.Sleep(time.Minute)
		return nil
	}}
}
`

// fixtureRepo commits a CLI with two commands and returns its root.
func fixtureRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                     "module example.com/tool\n\ngo 1.22\n\nrequire github.com/spf13/cobra v1.0.0\n\nreplace github.com/spf13/cobra => ./third_party/cobra\n",
		"third_party/cobra/go.mod":   "module github.com/spf13/cobra\n\ngo 1.22\n",
		"third_party/cobra/cobra.go": fakeCobra,
		"cmd/tool/main.go":           fixtureMain,
		"internal/cli/root.go":       fixtureRoot,
		"internal/cli/status.go":     fixtureStatus,
		"internal/cli/greet.go":      fixtureGreet,
		"internal/cli/write.go":      fixtureWrite,
		"internal/cli/net.go":        fixtureNet,
		"internal/cli/sleep.go":      fixtureSleep,
		"README.md":                  "# tool\n",
	}
	writeFiles(t, dir, files)
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "base")
	return dir
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
