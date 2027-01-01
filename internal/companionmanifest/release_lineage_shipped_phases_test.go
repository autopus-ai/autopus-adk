package companionmanifest

// Append new release coordinates here. Older rows are grouped in releasePhases.
var shippedReleasePhases = []releasePhase{
	{
		// A74 follows A73 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 490132664.
		phase: "A74", tag: "v0.65.0", version: "0.65.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "fa7eb85af6c0f672e0fec3d1de78abb9caf9de8b",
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
		// A75 follows A74 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 491326834.
		phase: "A75", tag: "v0.66.0", version: "0.66.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "41b4c3f8f69323c3d494371b8738cc41642998f1",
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
		// A76 follows A75 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 497818439.
		phase: "A76", tag: "v0.67.0", version: "0.67.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "1baa4ddf8125a0bc552b636c0ba87593b3ccbdc9",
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
		// A77 follows A76 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 499179058.
		phase: "A77", tag: "v0.68.0", version: "0.68.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "9bf77f0b33210b82170ac86f0d248969c207e231",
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
		// A78 follows A77 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 499586171.
		phase: "A78", tag: "v0.68.1", version: "0.68.1",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "6626204f139b256f4e997fe4971fa10376abca8d",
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
		// A79 follows A78 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 500902446.
		phase: "A79", tag: "v0.68.2", version: "0.68.2",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "baf8ce2b87b75a579b6a213ccba057eb733c9f0c",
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
		// A80 follows A79 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 502768429.
		phase: "A80", tag: "v0.69.0", version: "0.69.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "7a43a6d6fdc147b2a1e7a6062c6bf9bac7216d1d",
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
		// A81 follows A80 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 503388748.
		phase: "A81", tag: "v0.70.0", version: "0.70.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "0895ac228325b6caf59752a2d35b20e74f3a3ddc",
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
		// A82 follows A81 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 503948043.
		phase: "A82", tag: "v0.71.0", version: "0.71.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "7d63c9063b4ad108602719c9f2d440e68b36d2f4",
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
		// A83 follows A82 under the same autopus-ai owner; the predecessor pins
		// are measured from immutable release 505406086.
		phase: "A83", tag: "v0.72.0", version: "0.72.0",
		acceptedField: "source-tree",
		rejects:       "unsignedTag",
		ancestorSHA:   "08f77c58df0dffe6cee93db5e0e63a71e19497c0",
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
