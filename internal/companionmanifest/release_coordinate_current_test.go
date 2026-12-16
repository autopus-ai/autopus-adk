package companionmanifest

import (
	"fmt"
	"regexp"
	"testing"
)

// The release contract tests name the coordinate being shipped through this
// file instead of repeating it as literals in every test.
//
// The phase, tag and version come from the last two rows of releasePhases, the
// append-only lineage table that the coordinate move clones forward. The
// predecessor pins below are the measured values of the current row's
// predecessor; advance-release-coordinate-apply.pl rewrites them from the
// measure-published-release.sh output. Neither source is read from the
// workflows and scripts the tests check, so a workflow or script that names
// another tag, version or commit still fails its test.
type releaseCoordinate struct {
	phase, tag, version                string
	priorPhase, priorTag, priorVersion string
	// priorCommit is the predecessor's immutable source commit, which the
	// current row pins as its ancestry requirement.
	priorCommit string
}

// currentPredecessorPins are the measured immutable facts of the published
// release the current coordinate follows. They change only on a coordinate
// move, and only by the move's measured substitution.
var currentPredecessorPins = struct {
	releaseID, treeSHA, tagObjectSHA     string
	amd64Archive, arm64Archive           string
	linuxAMD64Archive, linuxARM64Archive string
	tapCommit, caskBlob                  string
}{
	releaseID:         "481053918",
	treeSHA:           "87f3653eb779a044244177f5e00df69c91aeffc7",
	tagObjectSHA:      "d580539a0d0b6a6db5263247acc7ebece45fe734",
	amd64Archive:      "33faea4fbf02450987143aea18f6d08b44cd56f1b801b47cd0b327689c70b6ba",
	arm64Archive:      "13efa21579c670f9220836c2b2581933ab8c409eba4f3c9b3d1c6eb271646fc0",
	linuxAMD64Archive: "b2e57b3edb7a624a590cda1c0e2d6ebc8d3f1e89fb16f3f904fb07b54382cbc6",
	linuxARM64Archive: "47cbefb5e19ddd15426beecbbe8f05fa11f542086c4c7c2c9b2a069781d477a9",
	tapCommit:         "f3b02589955de770195dc721f7b6d87855235758",
	caskBlob:          "4ccfd7aeb0005f7391c3b981173fec45f50626cb",
}

func currentReleaseCoordinate() releaseCoordinate {
	if len(releasePhases) < 2 {
		panic("release lineage table declares no predecessor for the current coordinate")
	}
	current, prior := releasePhases[len(releasePhases)-1], releasePhases[len(releasePhases)-2]
	return releaseCoordinate{
		phase: current.phase, tag: current.tag, version: current.version,
		priorPhase: prior.phase, priorTag: prior.tag, priorVersion: prior.version,
		priorCommit: current.ancestorSHA,
	}
}

// archives lists the eight platform archives of the current release.
func (c releaseCoordinate) archives() []string {
	names := make([]string, 0, 8)
	for _, suffix := range []string{
		"darwin_amd64.tar.gz", "darwin_arm64.tar.gz", "linux_amd64.tar.gz", "linux_arm64.tar.gz",
		"windows_amd64.tar.gz", "windows_amd64.zip", "windows_arm64.tar.gz", "windows_arm64.zip",
	} {
		names = append(names, fmt.Sprintf("autopus-adk_%s_%s", c.version, suffix))
	}
	return names
}

func TestCurrentReleaseCoordinate_IsWellFormedAndSequential(t *testing.T) {
	coordinate := currentReleaseCoordinate()
	current := releasePhases[len(releasePhases)-1]
	if coordinate.priorPhase != current.priorPhase(t) {
		t.Fatalf("current %s follows %s in the lineage table, want %s",
			coordinate.phase, coordinate.priorPhase, current.priorPhase(t))
	}
	for _, pair := range [][2]string{{coordinate.tag, coordinate.version}, {coordinate.priorTag, coordinate.priorVersion}} {
		if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(pair[0]) || pair[0] != "v"+pair[1] {
			t.Fatalf("coordinate tag %q does not name version %q", pair[0], pair[1])
		}
	}
	pins := currentPredecessorPins
	for name, value := range map[string]string{
		"prior commit": coordinate.priorCommit, "tree": pins.treeSHA, "tag object": pins.tagObjectSHA,
		"tap commit": pins.tapCommit, "cask blob": pins.caskBlob,
	} {
		if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(value) {
			t.Fatalf("predecessor %s pin %q is not a Git object id", name, value)
		}
	}
	for _, value := range []string{pins.amd64Archive, pins.arm64Archive, pins.linuxAMD64Archive, pins.linuxARM64Archive} {
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(value) {
			t.Fatalf("predecessor archive pin %q is not a SHA-256 digest", value)
		}
	}
	if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(pins.releaseID) {
		t.Fatalf("predecessor release id %q is not a release id", pins.releaseID)
	}
}
