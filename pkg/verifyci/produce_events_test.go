package verifyci

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProduceRejectsPartialAndContradictoryStreams(t *testing.T) {
	const start = "{\"Action\":\"start\",\"Package\":\"p\"}\n"
	const run = "{\"Action\":\"run\",\"Package\":\"p\",\"Test\":\"TestA\"}\n"
	const pass = "{\"Action\":\"pass\",\"Package\":\"p\",\"Test\":\"TestA\"}\n"
	const end = "{\"Action\":\"pass\",\"Package\":\"p\"}\n"
	complete := start + run + pass + end
	pkgs, err := passedPackages(strings.NewReader(complete), io.Discard)
	require.NoError(t, err)
	require.Equal(t, []string{"p"}, pkgs)
	for _, s := range []string{run + pass + end, start + run + end, start + pass + end, start + run + pass, complete + end, complete + "{", strings.Replace(complete, "pass", "fail", 1)} {
		got, err := passedPackages(strings.NewReader(s), io.Discard)
		require.Error(t, err, "incomplete or failed package accepted: %s", s)
		require.Nil(t, got)
	}
}
