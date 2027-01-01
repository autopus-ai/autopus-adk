package cli

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGoTimingsRealStreamKeepsSetupSeparate(t *testing.T) {
	dir := newManifestRepo(t, map[string]string{
		"go.mod": "module example.org/service\n\ngo 1.26\n",
		"app_test.go": `package service
import ("testing";"time")
func setupDB(t *testing.T){
 start:=time.Now()
 time.Sleep(5*time.Millisecond)
 t.Attr("autopus.setup","setupDB "+time.Since(start).String())
}
func TestOne(t *testing.T){setupDB(t);t.Log("PRIVATE LOG CONTENT")}
func TestSlow(t *testing.T){setupDB(t);time.Sleep(120*time.Millisecond)}
`}, nil)
	t.Chdir(dir)
	raw, err := exec.Command("go", "test", "-count=1", "-json", ".").Output()
	require.NoError(t, err)
	run := func(data []byte) (string, error) {
		var stdout bytes.Buffer
		cmd := NewRootCmd()
		cmd.SetIn(bytes.NewReader(data))
		cmd.SetOut(&stdout)
		cmd.SetArgs([]string{"verify", "timings", "--test-log", "-", "--json"})
		err := cmd.ExecuteContext(t.Context())
		return stdout.String(), err
	}
	output, err := run(raw)
	require.NoError(t, err, output)
	require.NotContains(t, output, "PRIVATE LOG CONTENT")
	var result struct {
		Tests []struct {
			Test    string
			Seconds float64
		}
		Setup []struct {
			Name, Evidence string
			Calls          int
			Seconds        float64
		}
	}
	require.NoError(t, json.Unmarshal([]byte(output), &result))
	require.Len(t, result.Tests, 2)
	require.Equal(t, "TestSlow", result.Tests[0].Test)
	require.Greater(t, result.Tests[0].Seconds, result.Tests[1].Seconds)
	require.Len(t, result.Setup, 1)
	require.Equal(t, "setupDB", result.Setup[0].Name)
	require.Equal(t, "measured", result.Setup[0].Evidence)
	require.Equal(t, 2, result.Setup[0].Calls)
	require.GreaterOrEqual(t, result.Setup[0].Seconds, 0.01)
	require.Less(t, result.Setup[0].Seconds, result.Tests[0].Seconds+result.Tests[1].Seconds)
	for _, invalid := range []string{"not JSON", `{"Action":"pass","Package":"fake","Test":"TestOnlyEnd","Elapsed":3}`, strings.Split(string(raw), "\n")[0], string(raw) + "bad"} {
		_, err = run([]byte(invalid))
		require.ErrorContains(t, err, "go test -json")
	}
}
