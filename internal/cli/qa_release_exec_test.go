package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

func TestQAReleaseEvidence(t *testing.T) {
	dir := qaExecProject(t, strings.SplitN(qaExecCases, "  - id: greets-wrongly", 2)[0])
	folder := filepath.Join(dir, ".autopus", "qa", "journeys")
	require.NoError(t, privatedir.Ensure(folder))
	require.NoError(t, privatedir.WriteFile(folder, "login.yaml", []byte(`id: login
title: Login
surface: cli
lanes: [fast]
adapter: {id: custom-command}
command: {argv: [go, version]}
checks: [{id: smoke, type: unit_test}]
`)))
	run := func(shouldPass bool, args ...string) map[string]any {
		cmd := newQACmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(append(args, "--project-dir", dir, "--json"))
		err := cmd.Execute()
		if shouldPass {
			require.NoError(t, err, out.String())
		} else {
			require.Error(t, err)
		}
		data := decodeJSONMap(t, out.Bytes())["data"].(map[string]any)
		if args[0] == "full" {
			return data["release_result"].(map[string]any)
		}
		return data
	}
	require.Equal(t, "unverified", run(false, "release")["exec_verification"])
	require.Equal(t, "unverified", run(false, "full", "--run")["verification"])
	out, err := runQAExecCLI(t, dir, "--all")
	require.NoError(t, err, out)
	require.Equal(t, "passed", run(true, "release")["verification"])
	require.Equal(t, "passed", run(true, "full", "--run")["exec_verification"])
	missing := run(false, "release", "--require-journey", "fast/checkout")
	require.Equal(t, "unverified", missing["verification"])
	require.Contains(t, missing["blockers"].([]any)[0].(map[string]any)["reason"], "checkout")
	stats := run(true, "coverage")
	require.Equal(t, float64(1), stats["exec_statistics"].(map[string]any)["executed"])
	require.Equal(t, float64(50), stats["release_statistics"].(map[string]any)["execution_percent"])
}
