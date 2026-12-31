package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Use a real Go module. Only the HTTP boundary is simulated. A full local
// package run writes an independent witness outside the work tree.
func TestStopCIReusesOnlyMatchingWholeGoResults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX gh executable fixture")
	}
	root := newStopRepo(t, "")
	dir, err := filepath.EvalSymlinks(root)
	require.NoError(t, err)
	bin := t.TempDir()
	witness := filepath.Join(bin, "whole")
	t.Setenv("WHOLE_WITNESS", witness)
	writeTestFile(t, dir, "whole_test.go", `package stopgate
import("testing";"os")
func TestWhole(t *testing.T){
 if err:=os.WriteFile(os.Getenv("WHOLE_WITNESS"),[]byte("ran"),0600);err!=nil{t.Fatal(err)}
}`)
	commitAll(t, dir, "witness")
	writeTestFile(t, dir, "add.go", "package stopgate\nfunc Add(a,b int)int{return a+b}\nfunc Twice(n int)int{return n+n}\n")
	writeTestFile(t, dir, "new_test.go", `package stopgate
import "testing"
func TestTwice(t *testing.T){if Twice(3)!=6{t.Fatal("wrong result")}}`)
	tddProject(t, dir, "tdd", true)
	runGitCommand(t, dir, "remote", "add", "origin", "https://github.com/org/app.git")
	writeTestFile(t, bin, "gh", ciProviderFixture)
	require.NoError(t, os.Chmod(filepath.Join(bin, "gh"), 0755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CI_TREE", verifygate.ContentTree(t.Context(), dir))
	t.Setenv("CI_ENV", verifygate.EnvDigest(t.Context(), dir))
	policy := fmt.Sprintf(`{"repository":"org/app","branch":"main","workflow":".github/workflows/test.yml","workflow_sha256":"%s","checks":["whole"]}`, ciFixtureDigest)
	runGitCommand(t, dir, "config", "--local", "autopus.stopCI", policy)
	out := runStop(t, dir, t.Name())
	require.Empty(t, out.Decision, out.Reason)
	require.Contains(t, out.SystemMessage, "run 71")
	require.Contains(t, evidenceLast(t, dir), "run 71")
	require.NoFileExists(t, witness)
	// A cached CI pass must never suppress a local run after evidence drifts.
	t.Setenv("CI_ENV", "different")
	fallback := runStop(t, dir, t.Name())
	require.Contains(t, fallback.SystemMessage, "environment mismatch")
	require.FileExists(t, witness)
	// A reusable whole-package result does not replace the local before-change comparison.
	writeTestFile(t, dir, "new_test.go", `package stopgate
import "testing"
func TestOld(t *testing.T){if Add(1,2)!=3{t.Fatal("wrong sum")}}`)
	t.Setenv("CI_ENV", verifygate.EnvDigest(t.Context(), dir))
	t.Setenv("CI_TREE", verifygate.ContentTree(t.Context(), dir))
	old := runStop(t, dir, "old")
	require.Equal(t, "block", old.Decision, old.SystemMessage)
	require.Contains(t, old.Reason, "TestOld")
	require.Contains(t, old.SystemMessage, "run 71")
}

const ciFixtureDigest = "da7f739f627198465eeab537a6f7a435dc4a0c332f9e4a8462293eb3f4ab7ee0"
const ciProviderFixture = `#!/usr/bin/env python3
import sys,json,os,io,zipfile,hashlib
url=sys.argv[-1]
repo={"full_name":"org/app"}
sha="1"*40
tree=os.environ["CI_TREE"]
if "/workflows/test.yml/runs?" in url:
 print(json.dumps({"workflow_runs":[dict(id=71,run_attempt=1,head_branch="main",head_sha=sha,event="push",path=".github/workflows/test.yml",repository=repo,head_repository=repo,status="completed",conclusion="success")]}))
elif "/git/commits/" in url:
 print(json.dumps(dict(sha=sha,tree=dict(sha=tree))))
elif "/jobs?" in url:
 print(json.dumps(dict(total_count=1,jobs=[dict(id=25,run_id=71,run_attempt=1,head_sha=sha,name="whole",status="completed",conclusion="success")])))
elif "/contents/" in url:
 print(json.dumps(dict(type="file",encoding="base64",content="d29ya2Zsb3c=")))
elif "/artifacts" in url:
 b=io.BytesIO()
 with zipfile.ZipFile(b,"w") as z:
  z.writestr(zipfile.ZipInfo("receipt.json"),json.dumps(dict(schema="autopus.stop-go.v1",repository="org/app",run_id=71,attempt=1,sha=sha,tree=tree,environment=os.environ["CI_ENV"],packages=["stopgate"])))
 if url.endswith("/zip"):sys.stdout.buffer.write(b.getvalue())
 else:print(json.dumps(dict(total_count=1,artifacts=[dict(id=42,name="autopus-stop-go-71-1",size_in_bytes=len(b.getvalue()),digest="sha256:"+hashlib.sha256(b.getvalue()).hexdigest(),expired=False,workflow_run=dict(id=71,head_sha=sha))])))
else:sys.exit(1)
`

func TestStopCIRejectsIgnoredEmbeddedDependency(t *testing.T) {
	root := newStopRepo(t, "")
	root, err := filepath.EvalSymlinks(root)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "lib", "assets"), 0755))
	writeTestFile(t, root, ".gitignore", "lib/assets/local.txt\n")
	writeTestFile(t, root, "lib/assets/ci.txt", "tracked")
	writeTestFile(t, root, "lib/input.go", `package lib
import "embed"
//go:embed assets/*.txt
var Files embed.FS
`)
	writeTestFile(t, root, "input_test.go", `package stopgate
import("testing";"stopgate/lib")
func TestInputs(t *testing.T){
 if _,err:=lib.Files.ReadFile("assets/local.txt");err==nil {t.Fatal("unexpected local asset")}
}
`)
	commitAll(t, root, "tracked input")
	require.NoError(t, checkGoInputs(t.Context(), root, []string{"stopgate"}))
	writeTestFile(t, root, "lib/assets/local.txt", "ignored")
	require.ErrorContains(t, checkGoInputs(t.Context(), root, []string{"stopgate"}), "local.txt")
	cmd := exec.Command("go", "test", "-count=1", ".")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(out), "unexpected local asset")
}

func TestStopCIStillRequiresQAAfterAnotherRepositoryRound(t *testing.T) {
	root := newStopRepo(t, addSwapped)
	root, err := filepath.EvalSymlinks(root)
	require.NoError(t, err)
	isolateStop(t)
	optInFollowup(t, "on")
	writeTestFile(t, root, "new.go", "package stopgate\nfunc NewValue()int{return 1}\n")
	session := t.Name()
	writeStopState(session, "followup", "full")
	writeStopState(session, "qa-pending", followupTreeKey(t.TempDir()))
	in := stopHookInput{SessionID: session}
	require.NoError(t, armCIProof(t.Context(), in, root))
	cmd := newVerifyStopCmd()
	cmd.SetContext(t.Context())
	out := checkPendingQA(cmd, in, root, stopHookOutput{})
	require.Equal(t, "block", out.Decision)
	require.Contains(t, out.Reason, "QA unverified")
}
