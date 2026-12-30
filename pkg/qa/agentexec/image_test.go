package agentexec

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScreenInput(t *testing.T) {
	for _, target := range []Target{TargetClaude, TargetCodex} {
		runner := fakeRunner(t, nil, func(_ context.Context, args []string, dir, stdin string) (string, string, int, error) {
			if target == TargetClaude {
				require.Contains(t, stdin, `"media_type":"image/png"`)
				require.Contains(t, stdin, `"data":"cGl4ZWxz"`)
				require.Contains(t, args, "--tools=")
				return "{\"type\":\"system\"}\n{\"type\":\"result\",\"result\":\"answer\"}\n", "", 0, nil
			}
			require.Contains(t, strings.Join(args, " "), "--image step-0.png")
			return "answer", "", 0, nil
		})
		result, err := runner.Run(context.Background(), Request{Mode: ModeGenerate, Target: target, Prompt: "next", Screen: &ScreenImage{Filename: "step-0.png", PNG: []byte("pixels")}})
		require.NoError(t, err)
		require.Equal(t, "answer", result.Stdout)
	}
}
