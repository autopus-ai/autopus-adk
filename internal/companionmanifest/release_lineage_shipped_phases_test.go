package companionmanifest

// The coordinate rows from A46 on. This is the side that grows with every
// release, so it is kept apart from frozenReleasePhases; A22..A30 moved
// unchanged to release_lineage_settled_phases_test.go and A31..A45 to
// release_lineage_published_phases_test.go under the 300-line limit.
// Published rows are never rewritten; a new phase is appended below.
var shippedReleasePhases = []releasePhase{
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
	{
		// A52 follows A51 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 454371053.
		phase: "A52", tag: "v0.52.0", version: "0.52.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "cf398d49e4036762b4bc8915f98d14055e087dc1",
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
		// A53 follows A52 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 463258852.
		phase: "A53", tag: "v0.53.0", version: "0.53.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "2c791112514f18e5cb7d868cd16e674bc9b0618f",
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
		// A54 follows A53 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 464733289.
		phase: "A54", tag: "v0.54.0", version: "0.54.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "768a0fde45642a4a8228fc806015bbd1173c3756",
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
		// A55 follows A54 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 470322003.
		phase: "A55", tag: "v0.55.0", version: "0.55.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "35b70010c446bbc5d387fc363809917e1b52901d",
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
		// A56 follows A55 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 470932813.
		phase: "A56", tag: "v0.56.0", version: "0.56.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "15d27089349d2e2d5b73a3f0b9fd380571396b2f",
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
		// A57 follows A56 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 471846392.
		phase: "A57", tag: "v0.57.0", version: "0.57.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "7c671c52835158bebcba40df35df5b4ef69b5e94",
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
		// A58 follows A57 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 473034595.
		phase: "A58", tag: "v0.58.0", version: "0.58.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "b14de2a283d806df6acc4889c10d2b948cf39e74",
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
		// A59 follows A58 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 474608716.
		phase: "A59", tag: "v0.59.0", version: "0.59.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "069d4de37fc063cdfe05eb78475e44a273c662e3",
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
		// A60 follows A59 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 475597271.
		phase: "A60", tag: "v0.60.0", version: "0.60.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "35c21b0210798931ebbbae8b950594d9906f9c97",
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
		// A61 follows A60 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 476512693.
		phase: "A61", tag: "v0.60.1", version: "0.60.1",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "dd0e88f4038027259e7dbf5c68061876203929eb",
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
		// A62 follows A61 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 476913061.
		phase: "A62", tag: "v0.60.2", version: "0.60.2",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "8b7cfc7e0d38a152ddbaf7ecb3840bf0b16a8ba8",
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
		// A63 follows A62 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 477404484.
		phase: "A63", tag: "v0.60.3", version: "0.60.3",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "1a988119a2f0d19a635dce08d1832025ea4fb84c",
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
		// A64 follows A63 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 477573984.
		phase: "A64", tag: "v0.60.4", version: "0.60.4",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "b626e000ad0254488fe2a74b6b22106d5efbb27b",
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
