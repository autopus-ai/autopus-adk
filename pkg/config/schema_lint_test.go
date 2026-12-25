package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSharedComponentsAreValidated(t *testing.T) {
	ok := LintConf{SharedComponents: []SharedComponent{{Path: "src/ui/dialog.tsx", Replaces: []string{"@radix-ui/react-dialog", "antd#Modal", "#internal/toast"}}}}
	require.NoError(t, ok.validate())
	for name, c := range map[string]SharedComponent{
		"no path":         {Replaces: []string{"antd"}},
		"outside":         {Path: "../ui", Replaces: []string{"antd"}},
		"whole project":   {Path: "./", Replaces: []string{"antd"}},
		"nothing wrapped": {Path: "src/ui"},
		"relative module": {Path: "src/ui", Replaces: []string{"./dialog"}},
		"empty export":    {Path: "src/ui", Replaces: []string{"antd#"}},
	} {
		t.Run(name, func(t *testing.T) {
			require.ErrorContains(t, LintConf{SharedComponents: []SharedComponent{c}}.validate(), "lint.shared_components[0]")
		})
	}
}

func TestSplitExport(t *testing.T) {
	for in, want := range map[string][2]string{
		"antd": {"antd", ""}, "@mui/material#Dialog": {"@mui/material", "Dialog"},
		"#internal/toast": {"#internal/toast", ""}, "#internal/toast#Toast": {"#internal/toast", "Toast"},
	} {
		module, export, named := SplitExport(in)
		require.Equal(t, want, [2]string{module, export}, in)
		require.Equal(t, want[1] != "", named, in)
	}
}
