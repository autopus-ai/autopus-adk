package companionmanifest

// releasedReleasePhases holds the A46..A51 rows, moved unchanged out of
// release_lineage_shipped_phases_test.go (A46..A48 by way of
// release_lineage_published_phases_test.go) when each file reached the 300-line
// source limit. These rows are published history: never rewrite one, and
// append new phases to shippedReleasePhases instead.
var releasedReleasePhases = []releasePhase{
	{
		// A46 follows A45 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 441368606.
		phase: "A46", tag: "v0.51.5", version: "0.51.5",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "4312105591a74f79ed3f62a7023423d49a2944f0",
		extraSourceGates: []string{
			"COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED",
			"release-tag-signing-2026-q3-r2.pub",
			"SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ",
			`verify-tag "refs/tags/$GITHUB_REF_NAME"`,
		},
		pinsRepository: true, pinsEvidenceSource: true, pinsTagObject: true,
		pinsReleaseID: true, callerTreeSHA: true, callerReleaseID: true,
		bridgePredecessor: true,
	},
	{
		// A47 follows A46 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 441700303.
		phase: "A47", tag: "v0.51.6", version: "0.51.6",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "8ab8b182c425ab8a68112293e8ab272ff3765dcb",
		extraSourceGates: []string{
			"COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED",
			"release-tag-signing-2026-q3-r2.pub",
			"SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ",
			`verify-tag "refs/tags/$GITHUB_REF_NAME"`,
		},
		pinsRepository: true, pinsEvidenceSource: true, pinsTagObject: true,
		pinsReleaseID: true, callerTreeSHA: true, callerReleaseID: true,
		bridgePredecessor: true,
	},
	{
		// A48 follows A47 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 443543192.
		phase: "A48", tag: "v0.51.7", version: "0.51.7",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "ea183465fa5955c683cca89f9b5e2bd5e2c8ed09",
		extraSourceGates: []string{
			"COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED",
			"release-tag-signing-2026-q3-r2.pub",
			"SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ",
			`verify-tag "refs/tags/$GITHUB_REF_NAME"`,
		},
		pinsRepository: true, pinsEvidenceSource: true, pinsTagObject: true,
		pinsReleaseID: true, callerTreeSHA: true, callerReleaseID: true,
		bridgePredecessor: true,
	},
	{
		// A49 follows A48 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 444197313.
		phase: "A49", tag: "v0.51.8", version: "0.51.8",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "61306bee7b8d8202a398780de34551e90360fd06",
		extraSourceGates: []string{
			"COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED",
			"release-tag-signing-2026-q3-r2.pub",
			"SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ",
			`verify-tag "refs/tags/$GITHUB_REF_NAME"`,
		},
		pinsRepository: true, pinsEvidenceSource: true, pinsTagObject: true,
		pinsReleaseID: true, callerTreeSHA: true, callerReleaseID: true,
		bridgePredecessor: true,
	},
	{
		// A50 follows A49 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 449766415.
		phase: "A50", tag: "v0.51.9", version: "0.51.9",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "8994d90fce86befdf7b97ce53a0b25519ff26cab",
		extraSourceGates: []string{
			"COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED",
			"release-tag-signing-2026-q3-r2.pub",
			"SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ",
			`verify-tag "refs/tags/$GITHUB_REF_NAME"`,
		},
		pinsRepository: true, pinsEvidenceSource: true, pinsTagObject: true,
		pinsReleaseID: true, callerTreeSHA: true, callerReleaseID: true,
		bridgePredecessor: true,
	},
	{
		// A51 follows A50 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 450607149.
		phase: "A51", tag: "v0.51.10", version: "0.51.10",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "7b017f1751a16a3651913abd4e86a35c43c3ecd6",
		extraSourceGates: []string{
			"COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED",
			"release-tag-signing-2026-q3-r2.pub",
			"SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ",
			`verify-tag "refs/tags/$GITHUB_REF_NAME"`,
		},
		pinsRepository: true, pinsEvidenceSource: true, pinsTagObject: true,
		pinsReleaseID: true, callerTreeSHA: true, callerReleaseID: true,
		bridgePredecessor: true,
	},
}
