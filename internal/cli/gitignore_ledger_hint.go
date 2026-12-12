package cli

import (
	"fmt"
	"io"
	"os/exec"

	"github.com/insajin/autopus-adk/pkg/adapter/claude"
	"github.com/insajin/autopus-adk/pkg/adapter/omp"
)

// permissionLedgerRel is the Claude permission ledger. The managed
// .gitignore ignores it, but a repository that committed it before keeps
// tracking it until someone untracks it.
const permissionLedgerRel = claude.PermissionLedgerPath

// permissionLedgerTrackedHint is the update line for a ledger git still
// tracks. Untracking stays the user's call: the commit that drops the file
// deletes it from every clone that pulls it, where the next update then
// starts a fresh ledger.
const permissionLedgerTrackedHint = "참고: " + permissionLedgerRel + "은 이제 .gitignore 대상인데 git이 아직 추적합니다. " +
	"로컬 파일은 두고 추적만 멈추려면 git rm --cached " + permissionLedgerRel

// ompOwnershipLedgerRel is the OMP model ownership ledger: owner-only state of
// this machine that no other checkout can vouch for.
const ompOwnershipLedgerRel = omp.OMPModelProjectOwnershipRelativePath

// ompOwnershipLedgerTrackedHint is the update line for an OMP ledger git still
// tracks. A tracked copy holds another checkout's records whatever its mode,
// so the fix moves it aside and lets the update rebuild it; a chmod would
// import those records instead.
const ompOwnershipLedgerTrackedHint = "참고: " + ompOwnershipLedgerRel + "은 이 기기 전용 기록인데 git이 추적합니다. " +
	"git rm --cached " + ompOwnershipLedgerRel + " 후 커밋하고, 체크아웃된 사본은 .autopus/ 밖으로 옮긴 뒤 auto update로 다시 만드세요. " +
	"권한(chmod)만 바꿔 쓰면 다른 체크아웃의 기록을 그대로 들여옵니다."

// hintTrackedPermissionLedger prints a hint for each machine-local ledger the
// git index of dir holds.
func hintTrackedPermissionLedger(out io.Writer, dir string) {
	if gitTracksPath(dir, permissionLedgerRel) {
		fmt.Fprintf(out, "  %s\n", permissionLedgerTrackedHint)
	}
	if gitTracksPath(dir, ompOwnershipLedgerRel) {
		fmt.Fprintf(out, "  %s\n", ompOwnershipLedgerTrackedHint)
	}
}

// gitTracksPath reports whether the git index of dir holds rel. Any git
// failure, such as no git binary or a directory outside a repository, reads
// as untracked: there is no index to clean. core.fsmonitor=false keeps git
// from starting a command the repository's own config names.
func gitTracksPath(dir, rel string) bool {
	cmd := exec.Command("git", "-c", "core.fsmonitor=false", "ls-files", "-z", "--", rel)
	cmd.Dir = dir
	out, err := cmd.Output()
	return err == nil && len(out) > 0
}
