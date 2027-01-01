package verifyci

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTimingsFailedTestsAreDiagnosticsNotSuccessfulCI(t *testing.T) {
	const log = `{"Action":"start","Package":"p"}
{"Action":"run","Package":"p","Test":"TestFailure"}
{"Action":"fail","Package":"p","Test":"TestFailure","Elapsed":12.5}
{"Action":"fail","Package":"p","Elapsed":15}
`
	report, err := ReadTimings(strings.NewReader(log))
	require.NoError(t, err)
	require.Len(t, report.Tests, 1)
	require.Equal(t, "fail", report.Tests[0].Status)
	require.Equal(t, 12.5, report.Tests[0].Seconds)
	for _, broken := range []string{
		strings.Replace(log, `,"Elapsed":12.5`, "", 1),
		strings.Replace(log, "12.5", "-3", 1),
		strings.Replace(log, `"Action":"fail","Package":"p","Elapsed"`, `"Action":"pass","Package":"p","Elapsed"`, 1),
		strings.TrimSuffix(log, "{\"Action\":\"fail\",\"Package\":\"p\",\"Elapsed\":15}\n"),
	} {
		_, err := ReadTimings(strings.NewReader(broken))
		require.Error(t, err)
	}
}

func TestTimingsKeepSubtestAndPackageIdentities(t *testing.T) {
	const data = `{"Action":"start","Package":"p"}
{"Action":"run","Package":"p","Test":"TestSuite"}
{"Action":"run","Package":"p","Test":"TestSuite/first"}
{"Action":"attr","Package":"p","Test":"TestSuite/first","Key":"autopus.setup","Value":"seed 250ms"}
{"Action":"pass","Package":"p","Test":"TestSuite/first","Elapsed":1}
{"Action":"run","Package":"p","Test":"TestSuite/second"}
{"Action":"attr","Package":"p","Test":"TestSuite/second","Key":"autopus.setup","Value":"seed 450ms"}
{"Action":"pass","Package":"p","Test":"TestSuite/second","Elapsed":2}
{"Action":"pass","Package":"p","Test":"TestSuite","Elapsed":3.5}
{"Action":"pass","Package":"p","Elapsed":4}
`
	other := strings.ReplaceAll(data, `"p"`, `"q"`)
	report, err := ReadTimings(strings.NewReader(data + other))
	require.NoError(t, err)
	require.Len(t, report.Setup, 2)
	require.Equal(t, "p", report.Setup[0].Package)
	require.Equal(t, "q", report.Setup[1].Package)
	require.InDelta(t, 0.7, report.Setup[0].Seconds, 0.0001)
	require.Equal(t, 2, report.Setup[0].Calls)
	require.Len(t, report.Tests, 6)
	require.Equal(t, "TestSuite", report.Tests[0].Test)
	require.Equal(t, 3.5, report.Tests[0].Seconds)
}
