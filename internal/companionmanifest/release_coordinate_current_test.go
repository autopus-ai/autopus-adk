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
	releaseID:         "477404484",
	treeSHA:           "d8d97194e29b346c92388d20b32a9882c5e80e35",
	tagObjectSHA:      "bb06c788f1d6e105bef27e1defab63799234a64b",
	amd64Archive:      "b7a612546454e20b561e2d6d6cbad54adde94984ded0153e7d2d2f61d233ee0a",
	arm64Archive:      "3968c30989bb90fbf02332d2fa5950a73c5c1693e5b0137187dd640c467b91a1",
	linuxAMD64Archive: "38797e8b0cac98168a826bed2854e79a5e04b8e30b7361ee4a782752cb0d9839",
	linuxARM64Archive: "ca443c770fb7a1793f5115d776d73574571cc65bc1e02419f215e809e9413047",
	tapCommit:         "41ee19395eec1465f42a26face47f4ad6288e1ab",
	caskBlob:          "5e8c9fce3ad2c99e22717afee5fd1fa120311ce4",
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
