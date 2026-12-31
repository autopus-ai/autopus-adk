package verifyci

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type archiveFixture struct{ list, body []byte }

func (f archiveFixture) Get(_ context.Context, name string) ([]byte, error) {
	switch name {
	case "repos/team/proj/actions/runs/23/artifacts?name=autopus-stop-go-23-2&per_page=100":
		return f.list, nil
	case "repos/team/proj/actions/artifacts/85/zip":
		return f.body, nil
	}
	return nil, errors.New("unexpected endpoint")
}
func makeProofZip(t *testing.T, r GoTestReceipt) archiveFixture {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create("receipt.json")
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(w).Encode(r))
	require.NoError(t, z.Close())
	list := fmt.Sprintf(`{"total_count":1,"artifacts":[{"id":85,"name":"autopus-stop-go-23-2","expired":false,"digest":"sha256:%x","size_in_bytes":%d,"workflow_run":{"id":23,"head_sha":"%s"}}]}`, sha256.Sum256(b.Bytes()), b.Len(), strings.Repeat("a", 40))
	return archiveFixture{[]byte(list), b.Bytes()}
}

func TestWholePackageProofBoundToAttemptEnvironmentAndScope(t *testing.T) {
	run := VerifiedRun{ID: 23, Attempt: 2, SHA: strings.Repeat("a", 40), Tree: strings.Repeat("b", 40)}
	good := GoTestReceipt{Schema: "autopus.stop-go.v1", Repository: "team/proj", RunID: 23, Attempt: 2, SHA: run.SHA, Tree: run.Tree, Environment: "linux-ci", Packages: []string{"project/api", "project/db"}}
	check := func(api archiveFixture) error {
		return checkReceipt(t.Context(), api, "team/proj", run, "linux-ci", []string{"project/api", "project/db"})
	}
	require.NoError(t, check(makeProofZip(t, good)))
	for label, mutate := range map[string]func(*GoTestReceipt){
		"partial":           func(r *GoTestReceipt) { r.Packages = []string{"project/api"} },
		"wrong environment": func(r *GoTestReceipt) { r.Environment = "darwin" },
		"old attempt":       func(r *GoTestReceipt) { r.Attempt = 1 },
		"wrong commit":      func(r *GoTestReceipt) { r.SHA = strings.Repeat("c", 40) },
		"other tree":        func(r *GoTestReceipt) { r.Tree = strings.Repeat("d", 40) },
		"other repo":        func(r *GoTestReceipt) { r.Repository = "another/proj" },
	} {
		t.Run(label, func(t *testing.T) { bad := good; mutate(&bad); require.Error(t, check(makeProofZip(t, bad))) })
	}
	f := makeProofZip(t, good)
	f.body[0] ^= 1
	require.ErrorContains(t, check(f), "digest")
	f = makeProofZip(t, good)
	f.list = bytes.ReplaceAll(f.list, []byte("false"), []byte("true"))
	require.Error(t, check(f))
}
