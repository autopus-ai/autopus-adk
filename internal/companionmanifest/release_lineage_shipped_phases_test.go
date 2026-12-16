package companionmanifest

// The coordinate rows from A52 on. This is the side that grows with every
// release, so it is kept apart from frozenReleasePhases; A22..A30 moved
// unchanged to release_lineage_settled_phases_test.go, A31..A45 to
// release_lineage_published_phases_test.go and A46..A51 to
// release_lineage_released_phases_test.go under the 300-line limit.
// Published rows are never rewritten; a new phase is appended below.
var shippedReleasePhases = []releasePhase{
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
	{
		// A65 follows A64 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 478103098.
		phase: "A65", tag: "v0.60.5", version: "0.60.5",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "9c36a402b8133367f0b7907f518ec191a752f1f5",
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
		// A66 follows A65 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 479069089.
		phase: "A66", tag: "v0.60.6", version: "0.60.6",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "e939df5cbe63909e6946eea9a8aa69b01ede065f",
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
		// A67 follows A66 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 479508114.
		phase: "A67", tag: "v0.60.7", version: "0.60.7",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "4d0d290de85d7c7b471945ec2e8ae61d340b0b00",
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
		// A68 follows A67 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 479945630.
		phase: "A68", tag: "v0.60.8", version: "0.60.8",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "ce5b261582ea97f9e614169b2619db417b6d5b5e",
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
		// A69 follows A68 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 480862671.
		phase: "A69", tag: "v0.60.9", version: "0.60.9",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "35db41d307840f77562902f41719e412c092210c",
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
		// A70 follows A69 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 481053918.
		phase: "A70", tag: "v0.61.0", version: "0.61.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "bfbca9318b3fdd144245aa40e142fc7391c0f560",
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
