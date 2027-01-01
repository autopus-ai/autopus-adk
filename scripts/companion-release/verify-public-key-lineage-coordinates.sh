#!/usr/bin/env bash

# @AX:NOTE [AUTO]: Append a phase only after immutable evidence pins exist; every phase trusts its direct predecessor.
# The verifier sources the historical pin helpers first. Phase links through
# A60 and A77 are in the A57 helper, and A61 through A76 and A78 through A80 are in the
# A78 helper. Keep the two latest phase links here for the next advance.
readonly A81_REPOSITORY='autopus-ai/autopus-adk' A82_TAG='v0.71.0' A82_VERSION='0.71.0'
# A81 shipped the same fifteen-asset set as A80 under the same owner, all
# measured from the immutable release 503948043. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A81_RELEASE_ID='503948043'
readonly A81_COMMIT_SHA='7d63c9063b4ad108602719c9f2d440e68b36d2f4'
readonly A81_TREE_SHA='b023254fbeffb7e2e472f045de679981f2251983'
readonly A81_TAG_OBJECT_SHA='5149e6d9c205840e065a0d3b2f942fcc97b29d64'
readonly A81_CHECKSUMS_SHA256='1818ef7c83021119f27e92eba1fed11823e9dfaef1e864c30ded36f6b16b08c4'
readonly A81_AMD64_ARCHIVE_SHA256='4c636b2f32606d9d900e7e62e71df1cf6c24fad9aa69c8887287c2bb3a29c1e4'
readonly A81_ARM64_ARCHIVE_SHA256='f2a59b62225db3b9ea966c50595005fd7de4a79165226eb07debf1a829d140a1'
readonly A81_LINUX_AMD64_ARCHIVE_SHA256='377bdf74c2f021c6c83136323ceb6ff1a084626f952a08333f760fb704c37c68'
readonly A81_LINUX_ARM64_ARCHIVE_SHA256='5d4d591d4991dd97280d8659535f205bc3f964e90e1e8f5dbf94070e12b41f3c'
readonly A81_AMD64_MANIFEST_SHA256='b5004ad248148c9d4b7e54b04968fbbae6e929a884e7534638e733540fa24278'
readonly A81_ARM64_MANIFEST_SHA256='10e765724858926bc3456bdbbd2643945c1398e59cc687dec09d2b56c4e67a11'
readonly A82_REPOSITORY='autopus-ai/autopus-adk' A83_TAG='v0.72.0' A83_VERSION='0.72.0'
# A82 shipped the same fifteen-asset set as A81 under the same owner, all
# measured from the immutable release 505406086. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A82_RELEASE_ID='505406086'
readonly A82_COMMIT_SHA='08f77c58df0dffe6cee93db5e0e63a71e19497c0'
readonly A82_TREE_SHA='70f3c7ce0207c442bcf57ed81e2284982a32f5bc'
readonly A82_TAG_OBJECT_SHA='39364cc57b9c23bc9ba3410aead4cdcbd67d8689'
readonly A82_CHECKSUMS_SHA256='39ad316095ac8f56eb4f88ef17afdf97ec399634c63ddec6aa72f8b63853bc5d'
readonly A82_AMD64_ARCHIVE_SHA256='50affd0a1188f4e3582c0f784ecc3e313882d09885f4e277cc778fa37d4160a4'
readonly A82_ARM64_ARCHIVE_SHA256='601c918c48e9b6049dea652976549db4b0af9707ba12a385be2ae808795b3017'
readonly A82_LINUX_AMD64_ARCHIVE_SHA256='fbee391243df0d01b9d2842e66f8cd31a616d6cdbb10f342b096fdd1270b9b72'
readonly A82_LINUX_ARM64_ARCHIVE_SHA256='9baaec373f6224148479fbcb901b2b49377c83a5e4b89cffedf6c0611cc2d5aa'
readonly A82_AMD64_MANIFEST_SHA256='dd3ccc899aae8c53d2cf1ff316a24573cfbb7bba5d75cc0696d41cfb206803ba'
readonly A82_ARM64_MANIFEST_SHA256='7ce3567d4503d91c63044fe14c39d5eaadbad65c0af90e92e28ea361ee2955d9'
readonly A0_EVIDENCE_SOURCE='immutable A0 GitHub release'

require_environment GITHUB_REF_NAME
COMPANION_VERSION="${GITHUB_REF_NAME#v}"
prior_release_id='' prior_tree='' prior_linux_amd64_archive='' prior_linux_arm64_archive=''
if [[ "$GITHUB_REF_NAME" == 'v0.50.69' && "$COMPANION_VERSION" == '0.50.69' ]]; then
  release_phase='A0'
  printf 'companion release lineage: %s bootstrap accepted for %s@%s\n' "$release_phase" "$A0_REPOSITORY" "$A0_TAG"
  exit 0
elif [[ "$GITHUB_REF_NAME" == "$A1_TAG" && "$COMPANION_VERSION" == "$A1_VERSION" ]]; then
  release_phase='A1' prior_phase='A0' prior_repository="$A0_REPOSITORY" prior_evidence_source="$A0_EVIDENCE_SOURCE"
  prior_tag="$A0_TAG" prior_version="$A0_VERSION" prior_commit="$A0_COMMIT_SHA"
  prior_tag_object='' prior_checksums="$A0_CHECKSUMS_SHA256" prior_amd64_archive='' prior_arm64_archive=''
  prior_amd64_manifest="$A0_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A0_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A2_TAG" && "$COMPANION_VERSION" == "$A2_VERSION" ]]; then
  release_phase='A2' prior_phase='A1' prior_repository="$A1_REPOSITORY" prior_evidence_source='immutable A1 GitHub release'
  prior_tag="$A1_TAG" prior_version="$A1_VERSION" prior_commit="$A1_COMMIT_SHA"
  prior_tag_object="$A1_TAG_OBJECT_SHA" prior_checksums="$A1_CHECKSUMS_SHA256" prior_amd64_archive="$A1_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A1_ARM64_ARCHIVE_SHA256"
  prior_amd64_manifest="$A1_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A1_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A3_TAG" && "$COMPANION_VERSION" == "$A3_VERSION" ]]; then
  release_phase='A3' prior_phase='A2' prior_repository="$A2_REPOSITORY" prior_evidence_source='immutable A2 GitHub release'
  prior_tag="$A2_TAG" prior_version="$A2_VERSION" prior_commit="$A2_COMMIT_SHA"
  prior_tag_object="$A2_TAG_OBJECT_SHA" prior_checksums="$A2_CHECKSUMS_SHA256" prior_amd64_archive="$A2_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A2_ARM64_ARCHIVE_SHA256"
  prior_amd64_manifest="$A2_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A2_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A4_TAG" && "$COMPANION_VERSION" == "$A4_VERSION" ]]; then
  release_phase='A4' prior_phase='A3' prior_repository="$A3_REPOSITORY" prior_evidence_source='immutable A3 GitHub release' prior_tag="$A3_TAG" prior_version="$A3_VERSION" prior_commit="$A3_COMMIT_SHA"
  prior_tag_object="$A3_TAG_OBJECT_SHA" prior_checksums="$A3_CHECKSUMS_SHA256" prior_amd64_archive="$A3_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A3_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A3_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A3_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A5_TAG" && "$COMPANION_VERSION" == "$A5_VERSION" ]]; then
  release_phase='A5' prior_phase='A4' prior_repository="$A4_REPOSITORY" prior_evidence_source='immutable A4 GitHub release' prior_tag="$A4_TAG" prior_version="$A4_VERSION" prior_commit="$A4_COMMIT_SHA"
  prior_tag_object="$A4_TAG_OBJECT_SHA" prior_checksums="$A4_CHECKSUMS_SHA256" prior_amd64_archive="$A4_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A4_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A4_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A4_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A6_TAG" && "$COMPANION_VERSION" == "$A6_VERSION" ]]; then
  release_phase='A6' prior_phase='A5' prior_repository="$A5_REPOSITORY" prior_evidence_source='immutable A5 GitHub release' prior_tag="$A5_TAG" prior_version="$A5_VERSION" prior_commit="$A5_COMMIT_SHA"
  prior_tag_object="$A5_TAG_OBJECT_SHA" prior_checksums="$A5_CHECKSUMS_SHA256" prior_amd64_archive="$A5_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A5_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A5_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A5_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A7_TAG" && "$COMPANION_VERSION" == "$A7_VERSION" ]]; then
  release_phase='A7' prior_phase='A6' prior_repository="$A6_REPOSITORY" prior_evidence_source='immutable A6 GitHub release' prior_tag="$A6_TAG" prior_version="$A6_VERSION" prior_commit="$A6_COMMIT_SHA"
  prior_tag_object="$A6_TAG_OBJECT_SHA" prior_checksums="$A6_CHECKSUMS_SHA256" prior_amd64_archive="$A6_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A6_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A6_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A6_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A8_TAG" && "$COMPANION_VERSION" == "$A8_VERSION" ]]; then
  release_phase='A8' prior_phase='A7' prior_repository="$A7_REPOSITORY" prior_evidence_source='immutable A7 GitHub release' prior_tag="$A7_TAG" prior_version="$A7_VERSION" prior_commit="$A7_COMMIT_SHA" prior_tree="$A7_TREE_SHA"
  prior_tag_object="$A7_TAG_OBJECT_SHA" prior_checksums="$A7_CHECKSUMS_SHA256" prior_amd64_archive="$A7_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A7_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A7_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A7_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A9_TAG" && "$COMPANION_VERSION" == "$A9_VERSION" ]]; then
  release_phase='A9' prior_phase='A8' prior_repository="$A8_REPOSITORY" prior_evidence_source='immutable A8 GitHub release' prior_tag="$A8_TAG" prior_version="$A8_VERSION" prior_commit="$A8_COMMIT_SHA" prior_tree="$A8_TREE_SHA"
  prior_tag_object="$A8_TAG_OBJECT_SHA" prior_checksums="$A8_CHECKSUMS_SHA256" prior_amd64_archive="$A8_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A8_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A8_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A8_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A10_TAG" && "$COMPANION_VERSION" == "$A10_VERSION" ]]; then
  release_phase='A10' prior_phase='A9' prior_repository="$A9_REPOSITORY" prior_evidence_source='immutable A9 GitHub release' prior_tag="$A9_TAG" prior_version="$A9_VERSION" prior_commit="$A9_COMMIT_SHA" prior_tree="$A9_TREE_SHA"
  prior_tag_object="$A9_TAG_OBJECT_SHA" prior_checksums="$A9_CHECKSUMS_SHA256" prior_amd64_archive="$A9_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A9_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A9_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A9_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A11_TAG" && "$COMPANION_VERSION" == "$A11_VERSION" ]]; then
  release_phase='A11' prior_phase='A10' prior_repository="$A10_REPOSITORY" prior_evidence_source='immutable A10 GitHub release' prior_tag="$A10_TAG" prior_version="$A10_VERSION" prior_commit="$A10_COMMIT_SHA" prior_tree="$A10_TREE_SHA"
  prior_tag_object="$A10_TAG_OBJECT_SHA" prior_checksums="$A10_CHECKSUMS_SHA256" prior_amd64_archive="$A10_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A10_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A10_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A10_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A12_TAG" && "$COMPANION_VERSION" == "$A12_VERSION" ]]; then
  release_phase='A12' prior_phase='A11' prior_repository="$A11_REPOSITORY" prior_evidence_source='immutable A11 GitHub release' prior_tag="$A11_TAG" prior_version="$A11_VERSION" prior_commit="$A11_COMMIT_SHA" prior_tree="$A11_TREE_SHA"
  prior_tag_object="$A11_TAG_OBJECT_SHA" prior_checksums="$A11_CHECKSUMS_SHA256" prior_amd64_archive="$A11_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A11_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A11_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A11_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A13_TAG" && "$COMPANION_VERSION" == "$A13_VERSION" ]]; then
  release_phase='A13' prior_phase='A12' prior_repository="$A12_REPOSITORY" prior_evidence_source='immutable A12 GitHub release' prior_tag="$A12_TAG" prior_version="$A12_VERSION" prior_commit="$A12_COMMIT_SHA" prior_tree="$A12_TREE_SHA"
  prior_tag_object="$A12_TAG_OBJECT_SHA" prior_checksums="$A12_CHECKSUMS_SHA256" prior_amd64_archive="$A12_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A12_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A12_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A12_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A14_TAG" && "$COMPANION_VERSION" == "$A14_VERSION" ]]; then
  release_phase='A14' prior_phase='A13' prior_repository="$A13_REPOSITORY" prior_evidence_source='immutable A13 GitHub release' prior_tag="$A13_TAG" prior_version="$A13_VERSION" prior_commit="$A13_COMMIT_SHA" prior_tree="$A13_TREE_SHA"
  prior_tag_object="$A13_TAG_OBJECT_SHA" prior_checksums="$A13_CHECKSUMS_SHA256" prior_amd64_archive="$A13_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A13_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A13_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A13_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A15_TAG" && "$COMPANION_VERSION" == "$A15_VERSION" ]]; then
  release_phase='A15' prior_phase='A14' prior_repository="$A14_REPOSITORY" prior_evidence_source='immutable A14 GitHub release' prior_tag="$A14_TAG" prior_version="$A14_VERSION" prior_commit="$A14_COMMIT_SHA" prior_tree="$A14_TREE_SHA"
  prior_tag_object="$A14_TAG_OBJECT_SHA" prior_checksums="$A14_CHECKSUMS_SHA256" prior_amd64_archive="$A14_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A14_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A14_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A14_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A14_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A14_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A16_TAG" && "$COMPANION_VERSION" == "$A16_VERSION" ]]; then
  release_phase='A16' prior_phase='A15' prior_repository="$A15_REPOSITORY" prior_evidence_source='immutable A15 GitHub release' prior_tag="$A15_TAG" prior_version="$A15_VERSION" prior_commit="$A15_COMMIT_SHA" prior_tree="$A15_TREE_SHA"
  prior_tag_object="$A15_TAG_OBJECT_SHA" prior_checksums="$A15_CHECKSUMS_SHA256" prior_amd64_archive="$A15_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A15_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A15_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A15_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A15_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A15_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A17_TAG" && "$COMPANION_VERSION" == "$A17_VERSION" ]]; then
  release_phase='A17' prior_phase='A16' prior_repository="$A16_REPOSITORY" prior_evidence_source='immutable A16 GitHub release' prior_tag="$A16_TAG" prior_version="$A16_VERSION" prior_commit="$A16_COMMIT_SHA" prior_tree="$A16_TREE_SHA"
  prior_tag_object="$A16_TAG_OBJECT_SHA" prior_checksums="$A16_CHECKSUMS_SHA256" prior_amd64_archive="$A16_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A16_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A16_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A16_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A16_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A16_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A18_TAG" && "$COMPANION_VERSION" == "$A18_VERSION" ]]; then
  release_phase='A18' prior_phase='A17' prior_repository="$A17_REPOSITORY" prior_evidence_source='immutable A17 GitHub release' prior_tag="$A17_TAG" prior_version="$A17_VERSION" prior_commit="$A17_COMMIT_SHA" prior_release_id="$A17_RELEASE_ID" prior_tree="$A17_TREE_SHA"
  prior_tag_object="$A17_TAG_OBJECT_SHA" prior_checksums="$A17_CHECKSUMS_SHA256" prior_amd64_archive="$A17_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A17_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A17_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A17_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A17_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A17_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A19_TAG" && "$COMPANION_VERSION" == "$A19_VERSION" ]]; then
  release_phase='A19' prior_phase='A18' prior_repository="$A18_REPOSITORY" prior_evidence_source='immutable A18 GitHub release' prior_tag="$A18_TAG" prior_version="$A18_VERSION" prior_commit="$A18_COMMIT_SHA" prior_release_id="$A18_RELEASE_ID" prior_tree="$A18_TREE_SHA"
  prior_tag_object="$A18_TAG_OBJECT_SHA" prior_checksums="$A18_CHECKSUMS_SHA256" prior_amd64_archive="$A18_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A18_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A18_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A18_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A18_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A18_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A20_TAG" && "$COMPANION_VERSION" == "$A20_VERSION" ]]; then
  release_phase='A20' prior_phase='A19' prior_repository="$A19_REPOSITORY" prior_evidence_source='immutable A19 GitHub release' prior_tag="$A19_TAG" prior_version="$A19_VERSION" prior_commit="$A19_COMMIT_SHA" prior_release_id="$A19_RELEASE_ID" prior_tree="$A19_TREE_SHA"
  prior_tag_object="$A19_TAG_OBJECT_SHA" prior_checksums="$A19_CHECKSUMS_SHA256" prior_amd64_archive="$A19_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A19_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A19_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A19_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A19_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A19_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A21_TAG" && "$COMPANION_VERSION" == "$A21_VERSION" ]]; then
  release_phase='A21' prior_phase='A20' prior_repository="$A20_REPOSITORY" prior_evidence_source='immutable A20 GitHub release' prior_tag="$A20_TAG" prior_version="$A20_VERSION" prior_commit="$A20_COMMIT_SHA" prior_release_id="$A20_RELEASE_ID" prior_tree="$A20_TREE_SHA"
  prior_tag_object="$A20_TAG_OBJECT_SHA" prior_checksums="$A20_CHECKSUMS_SHA256" prior_amd64_archive="$A20_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A20_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A20_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A20_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A20_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A20_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A22_TAG" && "$COMPANION_VERSION" == "$A22_VERSION" ]]; then
  release_phase='A22' prior_phase='A21' prior_repository="$A21_REPOSITORY" prior_evidence_source='immutable A21 GitHub release' prior_tag="$A21_TAG" prior_version="$A21_VERSION" prior_commit="$A21_COMMIT_SHA" prior_release_id="$A21_RELEASE_ID" prior_tree="$A21_TREE_SHA"
  prior_tag_object="$A21_TAG_OBJECT_SHA" prior_checksums="$A21_CHECKSUMS_SHA256" prior_amd64_archive="$A21_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A21_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A21_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A21_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A21_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A21_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A23_TAG" && "$COMPANION_VERSION" == "$A23_VERSION" ]]; then
  release_phase='A23' prior_phase='A22' prior_repository="$A22_REPOSITORY" prior_evidence_source='immutable A22 GitHub release' prior_tag="$A22_TAG" prior_version="$A22_VERSION" prior_commit="$A22_COMMIT_SHA" prior_release_id="$A22_RELEASE_ID" prior_tree="$A22_TREE_SHA"
  prior_tag_object="$A22_TAG_OBJECT_SHA" prior_checksums="$A22_CHECKSUMS_SHA256" prior_amd64_archive='' prior_arm64_archive="$A22_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive='' prior_linux_arm64_archive='' prior_amd64_manifest='' prior_arm64_manifest="$A22_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A24_TAG" && "$COMPANION_VERSION" == "$A24_VERSION" ]]; then
  release_phase='A24' prior_phase='A23' prior_repository="$A23_REPOSITORY" prior_evidence_source='immutable A23 GitHub release' prior_tag="$A23_TAG" prior_version="$A23_VERSION" prior_commit="$A23_COMMIT_SHA" prior_release_id="$A23_RELEASE_ID" prior_tree="$A23_TREE_SHA"
  # A23 published no standalone companion manifest asset, but the manifest
  # travels inside both darwin archives, so the pins are measured from there.
  prior_tag_object="$A23_TAG_OBJECT_SHA" prior_checksums="$A23_CHECKSUMS_SHA256" prior_amd64_archive="$A23_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A23_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A23_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A23_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A23_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A23_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A25_TAG" && "$COMPANION_VERSION" == "$A25_VERSION" ]]; then
  release_phase='A25' prior_phase='A24' prior_repository="$A24_REPOSITORY" prior_evidence_source='immutable A24 GitHub release' prior_tag="$A24_TAG" prior_version="$A24_VERSION" prior_commit="$A24_COMMIT_SHA" prior_release_id="$A24_RELEASE_ID" prior_tree="$A24_TREE_SHA"
  # A24 shipped the same shape as A23: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A24_TAG_OBJECT_SHA" prior_checksums="$A24_CHECKSUMS_SHA256" prior_amd64_archive="$A24_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A24_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A24_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A24_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A24_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A24_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A26_TAG" && "$COMPANION_VERSION" == "$A26_VERSION" ]]; then
  release_phase='A26' prior_phase='A25' prior_repository="$A25_REPOSITORY" prior_evidence_source='immutable A25 GitHub release' prior_tag="$A25_TAG" prior_version="$A25_VERSION" prior_commit="$A25_COMMIT_SHA" prior_release_id="$A25_RELEASE_ID" prior_tree="$A25_TREE_SHA"
  # A25 shipped the same shape as A24: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A25_TAG_OBJECT_SHA" prior_checksums="$A25_CHECKSUMS_SHA256" prior_amd64_archive="$A25_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A25_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A25_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A25_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A25_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A25_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A27_TAG" && "$COMPANION_VERSION" == "$A27_VERSION" ]]; then
  release_phase='A27' prior_phase='A26' prior_repository="$A26_REPOSITORY" prior_evidence_source='immutable A26 GitHub release' prior_tag="$A26_TAG" prior_version="$A26_VERSION" prior_commit="$A26_COMMIT_SHA" prior_release_id="$A26_RELEASE_ID" prior_tree="$A26_TREE_SHA"
  # A26 shipped the same shape as A25: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A26_TAG_OBJECT_SHA" prior_checksums="$A26_CHECKSUMS_SHA256" prior_amd64_archive="$A26_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A26_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A26_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A26_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A26_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A26_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A28_TAG" && "$COMPANION_VERSION" == "$A28_VERSION" ]]; then
  release_phase='A28' prior_phase='A27' prior_repository="$A27_REPOSITORY" prior_evidence_source='immutable A27 GitHub release' prior_tag="$A27_TAG" prior_version="$A27_VERSION" prior_commit="$A27_COMMIT_SHA" prior_release_id="$A27_RELEASE_ID" prior_tree="$A27_TREE_SHA"
  # A27 shipped the same shape as A26: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A27_TAG_OBJECT_SHA" prior_checksums="$A27_CHECKSUMS_SHA256" prior_amd64_archive="$A27_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A27_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A27_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A27_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A27_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A27_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A29_TAG" && "$COMPANION_VERSION" == "$A29_VERSION" ]]; then
  release_phase='A29' prior_phase='A28' prior_repository="$A28_REPOSITORY" prior_evidence_source='immutable A28 GitHub release' prior_tag="$A28_TAG" prior_version="$A28_VERSION" prior_commit="$A28_COMMIT_SHA" prior_release_id="$A28_RELEASE_ID" prior_tree="$A28_TREE_SHA"
  # A28 shipped the same shape as A27: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A28_TAG_OBJECT_SHA" prior_checksums="$A28_CHECKSUMS_SHA256" prior_amd64_archive="$A28_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A28_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A28_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A28_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A28_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A28_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A30_TAG" && "$COMPANION_VERSION" == "$A30_VERSION" ]]; then
  release_phase='A30' prior_phase='A29' prior_repository="$A29_REPOSITORY" prior_evidence_source='immutable A29 GitHub release' prior_tag="$A29_TAG" prior_version="$A29_VERSION" prior_commit="$A29_COMMIT_SHA" prior_release_id="$A29_RELEASE_ID" prior_tree="$A29_TREE_SHA"
  # A29 shipped the same shape as A28: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A29_TAG_OBJECT_SHA" prior_checksums="$A29_CHECKSUMS_SHA256" prior_amd64_archive="$A29_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A29_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A29_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A29_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A29_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A29_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A31_TAG" && "$COMPANION_VERSION" == "$A31_VERSION" ]]; then
  release_phase='A31' prior_phase='A30' prior_repository="$A30_REPOSITORY" prior_evidence_source='immutable A30 GitHub release' prior_tag="$A30_TAG" prior_version="$A30_VERSION" prior_commit="$A30_COMMIT_SHA" prior_release_id="$A30_RELEASE_ID" prior_tree="$A30_TREE_SHA"
  # A30 shipped the same shape as A29: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A30_TAG_OBJECT_SHA" prior_checksums="$A30_CHECKSUMS_SHA256" prior_amd64_archive="$A30_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A30_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A30_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A30_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A30_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A30_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A32_TAG" && "$COMPANION_VERSION" == "$A32_VERSION" ]]; then
  release_phase='A32' prior_phase='A31' prior_repository="$A31_REPOSITORY" prior_evidence_source='immutable A31 GitHub release' prior_tag="$A31_TAG" prior_version="$A31_VERSION" prior_commit="$A31_COMMIT_SHA" prior_release_id="$A31_RELEASE_ID" prior_tree="$A31_TREE_SHA"
  # A31 shipped the same shape as A30: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A31_TAG_OBJECT_SHA" prior_checksums="$A31_CHECKSUMS_SHA256" prior_amd64_archive="$A31_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A31_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A31_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A31_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A31_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A31_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A33_TAG" && "$COMPANION_VERSION" == "$A33_VERSION" ]]; then
  release_phase='A33' prior_phase='A32' prior_repository="$A32_REPOSITORY" prior_evidence_source='immutable A32 GitHub release' prior_tag="$A32_TAG" prior_version="$A32_VERSION" prior_commit="$A32_COMMIT_SHA" prior_release_id="$A32_RELEASE_ID" prior_tree="$A32_TREE_SHA"
  # A32 shipped the same shape as A31: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A32_TAG_OBJECT_SHA" prior_checksums="$A32_CHECKSUMS_SHA256" prior_amd64_archive="$A32_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A32_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A32_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A32_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A32_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A32_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A34_TAG" && "$COMPANION_VERSION" == "$A34_VERSION" ]]; then
  release_phase='A34' prior_phase='A33' prior_repository="$A33_REPOSITORY" prior_evidence_source='immutable A33 GitHub release' prior_tag="$A33_TAG" prior_version="$A33_VERSION" prior_commit="$A33_COMMIT_SHA" prior_release_id="$A33_RELEASE_ID" prior_tree="$A33_TREE_SHA"
  # A33 shipped the same shape as A32: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A33_TAG_OBJECT_SHA" prior_checksums="$A33_CHECKSUMS_SHA256" prior_amd64_archive="$A33_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A33_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A33_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A33_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A33_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A33_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A35_TAG" && "$COMPANION_VERSION" == "$A35_VERSION" ]]; then
  release_phase='A35' prior_phase='A34' prior_repository="$A34_REPOSITORY" prior_evidence_source='immutable A34 GitHub release' prior_tag="$A34_TAG" prior_version="$A34_VERSION" prior_commit="$A34_COMMIT_SHA" prior_release_id="$A34_RELEASE_ID" prior_tree="$A34_TREE_SHA"
  # A34 shipped the same shape as A33: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A34_TAG_OBJECT_SHA" prior_checksums="$A34_CHECKSUMS_SHA256" prior_amd64_archive="$A34_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A34_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A34_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A34_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A34_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A34_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A36_TAG" && "$COMPANION_VERSION" == "$A36_VERSION" ]]; then
  release_phase='A36' prior_phase='A35' prior_repository="$A35_REPOSITORY" prior_evidence_source='immutable A35 GitHub release' prior_tag="$A35_TAG" prior_version="$A35_VERSION" prior_commit="$A35_COMMIT_SHA" prior_release_id="$A35_RELEASE_ID" prior_tree="$A35_TREE_SHA"
  # A35 shipped the same shape as A34: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A35_TAG_OBJECT_SHA" prior_checksums="$A35_CHECKSUMS_SHA256" prior_amd64_archive="$A35_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A35_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A35_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A35_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A35_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A35_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A37_TAG" && "$COMPANION_VERSION" == "$A37_VERSION" ]]; then
  release_phase='A37' prior_phase='A36' prior_repository="$A36_REPOSITORY" prior_evidence_source='immutable A36 GitHub release' prior_tag="$A36_TAG" prior_version="$A36_VERSION" prior_commit="$A36_COMMIT_SHA" prior_release_id="$A36_RELEASE_ID" prior_tree="$A36_TREE_SHA"
  # A36 shipped the same shape as A35: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A36_TAG_OBJECT_SHA" prior_checksums="$A36_CHECKSUMS_SHA256" prior_amd64_archive="$A36_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A36_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A36_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A36_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A36_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A36_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A38_TAG" && "$COMPANION_VERSION" == "$A38_VERSION" ]]; then
  release_phase='A38' prior_phase='A37' prior_repository="$A37_REPOSITORY" prior_evidence_source='immutable A37 GitHub release' prior_tag="$A37_TAG" prior_version="$A37_VERSION" prior_commit="$A37_COMMIT_SHA" prior_release_id="$A37_RELEASE_ID" prior_tree="$A37_TREE_SHA"
  # A37 shipped the same shape as A36: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A37_TAG_OBJECT_SHA" prior_checksums="$A37_CHECKSUMS_SHA256" prior_amd64_archive="$A37_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A37_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A37_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A37_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A37_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A37_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A39_TAG" && "$COMPANION_VERSION" == "$A39_VERSION" ]]; then
  release_phase='A39' prior_phase='A38' prior_repository="$A38_REPOSITORY" prior_evidence_source='immutable A38 GitHub release' prior_tag="$A38_TAG" prior_version="$A38_VERSION" prior_commit="$A38_COMMIT_SHA" prior_release_id="$A38_RELEASE_ID" prior_tree="$A38_TREE_SHA"
  # A38 shipped the same shape as A37: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A38_TAG_OBJECT_SHA" prior_checksums="$A38_CHECKSUMS_SHA256" prior_amd64_archive="$A38_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A38_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A38_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A38_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A38_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A38_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A40_TAG" && "$COMPANION_VERSION" == "$A40_VERSION" ]]; then
  release_phase='A40' prior_phase='A39' prior_repository="$A39_REPOSITORY" prior_evidence_source='immutable A39 GitHub release' prior_tag="$A39_TAG" prior_version="$A39_VERSION" prior_commit="$A39_COMMIT_SHA" prior_release_id="$A39_RELEASE_ID" prior_tree="$A39_TREE_SHA"
  # A39 shipped the same shape as A38: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A39_TAG_OBJECT_SHA" prior_checksums="$A39_CHECKSUMS_SHA256" prior_amd64_archive="$A39_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A39_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A39_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A39_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A39_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A39_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A41_TAG" && "$COMPANION_VERSION" == "$A41_VERSION" ]]; then
  release_phase='A41' prior_phase='A40' prior_repository="$A40_REPOSITORY" prior_evidence_source='immutable A40 GitHub release' prior_tag="$A40_TAG" prior_version="$A40_VERSION" prior_commit="$A40_COMMIT_SHA" prior_release_id="$A40_RELEASE_ID" prior_tree="$A40_TREE_SHA"
  # A40 shipped the same shape as A39: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A40_TAG_OBJECT_SHA" prior_checksums="$A40_CHECKSUMS_SHA256" prior_amd64_archive="$A40_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A40_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A40_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A40_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A40_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A40_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A42_TAG" && "$COMPANION_VERSION" == "$A42_VERSION" ]]; then
  release_phase='A42' prior_phase='A41' prior_repository="$A41_REPOSITORY" prior_evidence_source='immutable A41 GitHub release' prior_tag="$A41_TAG" prior_version="$A41_VERSION" prior_commit="$A41_COMMIT_SHA" prior_release_id="$A41_RELEASE_ID" prior_tree="$A41_TREE_SHA"
  # A41 shipped the same shape as A40: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A41_TAG_OBJECT_SHA" prior_checksums="$A41_CHECKSUMS_SHA256" prior_amd64_archive="$A41_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A41_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A41_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A41_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A41_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A41_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A43_TAG" && "$COMPANION_VERSION" == "$A43_VERSION" ]]; then
  release_phase='A43' prior_phase='A42' prior_repository="$A42_REPOSITORY" prior_evidence_source='immutable A42 GitHub release' prior_tag="$A42_TAG" prior_version="$A42_VERSION" prior_commit="$A42_COMMIT_SHA" prior_release_id="$A42_RELEASE_ID" prior_tree="$A42_TREE_SHA"
  # A42 shipped the same shape as A41: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A42_TAG_OBJECT_SHA" prior_checksums="$A42_CHECKSUMS_SHA256" prior_amd64_archive="$A42_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A42_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A42_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A42_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A42_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A42_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A44_TAG" && "$COMPANION_VERSION" == "$A44_VERSION" ]]; then
  release_phase='A44' prior_phase='A43' prior_repository="$A43_REPOSITORY" prior_evidence_source='immutable A43 GitHub release' prior_tag="$A43_TAG" prior_version="$A43_VERSION" prior_commit="$A43_COMMIT_SHA" prior_release_id="$A43_RELEASE_ID" prior_tree="$A43_TREE_SHA"
  # A43 shipped the same shape as A42: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A43_TAG_OBJECT_SHA" prior_checksums="$A43_CHECKSUMS_SHA256" prior_amd64_archive="$A43_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A43_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A43_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A43_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A43_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A43_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A45_TAG" && "$COMPANION_VERSION" == "$A45_VERSION" ]]; then
  release_phase='A45' prior_phase='A44' prior_repository="$A44_REPOSITORY" prior_evidence_source='immutable A44 GitHub release' prior_tag="$A44_TAG" prior_version="$A44_VERSION" prior_commit="$A44_COMMIT_SHA" prior_release_id="$A44_RELEASE_ID" prior_tree="$A44_TREE_SHA"
  # A44 shipped the same shape as A43: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A44_TAG_OBJECT_SHA" prior_checksums="$A44_CHECKSUMS_SHA256" prior_amd64_archive="$A44_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A44_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A44_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A44_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A44_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A44_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A46_TAG" && "$COMPANION_VERSION" == "$A46_VERSION" ]]; then
  release_phase='A46' prior_phase='A45' prior_repository="$A45_REPOSITORY" prior_evidence_source='immutable A45 GitHub release' prior_tag="$A45_TAG" prior_version="$A45_VERSION" prior_commit="$A45_COMMIT_SHA" prior_release_id="$A45_RELEASE_ID" prior_tree="$A45_TREE_SHA"
  # A45 shipped the same shape as A44: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A45_TAG_OBJECT_SHA" prior_checksums="$A45_CHECKSUMS_SHA256" prior_amd64_archive="$A45_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A45_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A45_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A45_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A45_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A45_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A47_TAG" && "$COMPANION_VERSION" == "$A47_VERSION" ]]; then
  release_phase='A47' prior_phase='A46' prior_repository="$A46_REPOSITORY" prior_evidence_source='immutable A46 GitHub release' prior_tag="$A46_TAG" prior_version="$A46_VERSION" prior_commit="$A46_COMMIT_SHA" prior_release_id="$A46_RELEASE_ID" prior_tree="$A46_TREE_SHA"
  # A46 shipped the same shape as A45: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A46_TAG_OBJECT_SHA" prior_checksums="$A46_CHECKSUMS_SHA256" prior_amd64_archive="$A46_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A46_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A46_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A46_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A46_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A46_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A48_TAG" && "$COMPANION_VERSION" == "$A48_VERSION" ]]; then
  release_phase='A48' prior_phase='A47' prior_repository="$A47_REPOSITORY" prior_evidence_source='immutable A47 GitHub release' prior_tag="$A47_TAG" prior_version="$A47_VERSION" prior_commit="$A47_COMMIT_SHA" prior_release_id="$A47_RELEASE_ID" prior_tree="$A47_TREE_SHA"
  # A47 shipped the same shape as A46: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A47_TAG_OBJECT_SHA" prior_checksums="$A47_CHECKSUMS_SHA256" prior_amd64_archive="$A47_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A47_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A47_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A47_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A47_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A47_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A49_TAG" && "$COMPANION_VERSION" == "$A49_VERSION" ]]; then
  release_phase='A49' prior_phase='A48' prior_repository="$A48_REPOSITORY" prior_evidence_source='immutable A48 GitHub release' prior_tag="$A48_TAG" prior_version="$A48_VERSION" prior_commit="$A48_COMMIT_SHA" prior_release_id="$A48_RELEASE_ID" prior_tree="$A48_TREE_SHA"
  # A48 shipped the same shape as A47: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A48_TAG_OBJECT_SHA" prior_checksums="$A48_CHECKSUMS_SHA256" prior_amd64_archive="$A48_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A48_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A48_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A48_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A48_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A48_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A50_TAG" && "$COMPANION_VERSION" == "$A50_VERSION" ]]; then
  release_phase='A50' prior_phase='A49' prior_repository="$A49_REPOSITORY" prior_evidence_source='immutable A49 GitHub release' prior_tag="$A49_TAG" prior_version="$A49_VERSION" prior_commit="$A49_COMMIT_SHA" prior_release_id="$A49_RELEASE_ID" prior_tree="$A49_TREE_SHA"
  # A49 shipped the same shape as A48: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A49_TAG_OBJECT_SHA" prior_checksums="$A49_CHECKSUMS_SHA256" prior_amd64_archive="$A49_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A49_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A49_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A49_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A49_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A49_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A51_TAG" && "$COMPANION_VERSION" == "$A51_VERSION" ]]; then
  release_phase='A51' prior_phase='A50' prior_repository="$A50_REPOSITORY" prior_evidence_source='immutable A50 GitHub release' prior_tag="$A50_TAG" prior_version="$A50_VERSION" prior_commit="$A50_COMMIT_SHA" prior_release_id="$A50_RELEASE_ID" prior_tree="$A50_TREE_SHA"
  # A50 shipped the same shape as A49: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A50_TAG_OBJECT_SHA" prior_checksums="$A50_CHECKSUMS_SHA256" prior_amd64_archive="$A50_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A50_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A50_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A50_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A50_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A50_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A52_TAG" && "$COMPANION_VERSION" == "$A52_VERSION" ]]; then
  release_phase='A52' prior_phase='A51' prior_repository="$A51_REPOSITORY" prior_evidence_source='immutable A51 GitHub release' prior_tag="$A51_TAG" prior_version="$A51_VERSION" prior_commit="$A51_COMMIT_SHA" prior_release_id="$A51_RELEASE_ID" prior_tree="$A51_TREE_SHA"
  # A51 shipped the same shape as A50: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A51_TAG_OBJECT_SHA" prior_checksums="$A51_CHECKSUMS_SHA256" prior_amd64_archive="$A51_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A51_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A51_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A51_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A51_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A51_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A53_TAG" && "$COMPANION_VERSION" == "$A53_VERSION" ]]; then
  release_phase='A53' prior_phase='A52' prior_repository="$A52_REPOSITORY" prior_evidence_source='immutable A52 GitHub release' prior_tag="$A52_TAG" prior_version="$A52_VERSION" prior_commit="$A52_COMMIT_SHA" prior_release_id="$A52_RELEASE_ID" prior_tree="$A52_TREE_SHA"
  # A52 shipped the same shape as A51: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A52_TAG_OBJECT_SHA" prior_checksums="$A52_CHECKSUMS_SHA256" prior_amd64_archive="$A52_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A52_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A52_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A52_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A52_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A52_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A54_TAG" && "$COMPANION_VERSION" == "$A54_VERSION" ]]; then
  release_phase='A54' prior_phase='A53' prior_repository="$A53_REPOSITORY" prior_evidence_source='immutable A53 GitHub release' prior_tag="$A53_TAG" prior_version="$A53_VERSION" prior_commit="$A53_COMMIT_SHA" prior_release_id="$A53_RELEASE_ID" prior_tree="$A53_TREE_SHA"
  # A53 shipped the same shape as A52: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A53_TAG_OBJECT_SHA" prior_checksums="$A53_CHECKSUMS_SHA256" prior_amd64_archive="$A53_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A53_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A53_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A53_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A53_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A53_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A55_TAG" && "$COMPANION_VERSION" == "$A55_VERSION" ]]; then
  release_phase='A55' prior_phase='A54' prior_repository="$A54_REPOSITORY" prior_evidence_source='immutable A54 GitHub release' prior_tag="$A54_TAG" prior_version="$A54_VERSION" prior_commit="$A54_COMMIT_SHA" prior_release_id="$A54_RELEASE_ID" prior_tree="$A54_TREE_SHA"
  # A54 shipped the same shape as A53: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A54_TAG_OBJECT_SHA" prior_checksums="$A54_CHECKSUMS_SHA256" prior_amd64_archive="$A54_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A54_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A54_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A54_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A54_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A54_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A56_TAG" && "$COMPANION_VERSION" == "$A56_VERSION" ]]; then
  release_phase='A56' prior_phase='A55' prior_repository="$A55_REPOSITORY" prior_evidence_source='immutable A55 GitHub release' prior_tag="$A55_TAG" prior_version="$A55_VERSION" prior_commit="$A55_COMMIT_SHA" prior_release_id="$A55_RELEASE_ID" prior_tree="$A55_TREE_SHA"
  # A55 shipped the same shape as A54: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A55_TAG_OBJECT_SHA" prior_checksums="$A55_CHECKSUMS_SHA256" prior_amd64_archive="$A55_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A55_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A55_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A55_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A55_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A55_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A57_TAG" && "$COMPANION_VERSION" == "$A57_VERSION" ]]; then
  release_phase='A57' prior_phase='A56' prior_repository="$A56_REPOSITORY" prior_evidence_source='immutable A56 GitHub release' prior_tag="$A56_TAG" prior_version="$A56_VERSION" prior_commit="$A56_COMMIT_SHA" prior_release_id="$A56_RELEASE_ID" prior_tree="$A56_TREE_SHA"
  # A56 shipped the same shape as A55: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A56_TAG_OBJECT_SHA" prior_checksums="$A56_CHECKSUMS_SHA256" prior_amd64_archive="$A56_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A56_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A56_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A56_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A56_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A56_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A58_TAG" && "$COMPANION_VERSION" == "$A58_VERSION" ]]; then
  release_phase='A58' prior_phase='A57' prior_repository="$A57_REPOSITORY" prior_evidence_source='immutable A57 GitHub release' prior_tag="$A57_TAG" prior_version="$A57_VERSION" prior_commit="$A57_COMMIT_SHA" prior_release_id="$A57_RELEASE_ID" prior_tree="$A57_TREE_SHA"
  # A57 shipped the same shape as A56: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A57_TAG_OBJECT_SHA" prior_checksums="$A57_CHECKSUMS_SHA256" prior_amd64_archive="$A57_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A57_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A57_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A57_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A57_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A57_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A59_TAG" && "$COMPANION_VERSION" == "$A59_VERSION" ]]; then
  release_phase='A59' prior_phase='A58' prior_repository="$A58_REPOSITORY" prior_evidence_source='immutable A58 GitHub release' prior_tag="$A58_TAG" prior_version="$A58_VERSION" prior_commit="$A58_COMMIT_SHA" prior_release_id="$A58_RELEASE_ID" prior_tree="$A58_TREE_SHA"
  # A58 shipped the same shape as A57: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A58_TAG_OBJECT_SHA" prior_checksums="$A58_CHECKSUMS_SHA256" prior_amd64_archive="$A58_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A58_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A58_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A58_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A58_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A58_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A60_TAG" && "$COMPANION_VERSION" == "$A60_VERSION" ]]; then
  release_phase='A60' prior_phase='A59' prior_repository="$A59_REPOSITORY" prior_evidence_source='immutable A59 GitHub release' prior_tag="$A59_TAG" prior_version="$A59_VERSION" prior_commit="$A59_COMMIT_SHA" prior_release_id="$A59_RELEASE_ID" prior_tree="$A59_TREE_SHA"
  # A59 shipped the same shape as A58: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A59_TAG_OBJECT_SHA" prior_checksums="$A59_CHECKSUMS_SHA256" prior_amd64_archive="$A59_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A59_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A59_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A59_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A59_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A59_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A61_TAG" && "$COMPANION_VERSION" == "$A61_VERSION" ]]; then
  release_phase='A61' prior_phase='A60' prior_repository="$A60_REPOSITORY" prior_evidence_source='immutable A60 GitHub release' prior_tag="$A60_TAG" prior_version="$A60_VERSION" prior_commit="$A60_COMMIT_SHA" prior_release_id="$A60_RELEASE_ID" prior_tree="$A60_TREE_SHA"
  # A60 shipped the same shape as A59: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A60_TAG_OBJECT_SHA" prior_checksums="$A60_CHECKSUMS_SHA256" prior_amd64_archive="$A60_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A60_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A60_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A60_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A60_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A60_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A62_TAG" && "$COMPANION_VERSION" == "$A62_VERSION" ]]; then
  release_phase='A62' prior_phase='A61' prior_repository="$A61_REPOSITORY" prior_evidence_source='immutable A61 GitHub release' prior_tag="$A61_TAG" prior_version="$A61_VERSION" prior_commit="$A61_COMMIT_SHA" prior_release_id="$A61_RELEASE_ID" prior_tree="$A61_TREE_SHA"
  # A61 shipped the same shape as A60: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A61_TAG_OBJECT_SHA" prior_checksums="$A61_CHECKSUMS_SHA256" prior_amd64_archive="$A61_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A61_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A61_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A61_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A61_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A61_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A63_TAG" && "$COMPANION_VERSION" == "$A63_VERSION" ]]; then
  release_phase='A63' prior_phase='A62' prior_repository="$A62_REPOSITORY" prior_evidence_source='immutable A62 GitHub release' prior_tag="$A62_TAG" prior_version="$A62_VERSION" prior_commit="$A62_COMMIT_SHA" prior_release_id="$A62_RELEASE_ID" prior_tree="$A62_TREE_SHA"
  # A62 shipped the same shape as A61: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A62_TAG_OBJECT_SHA" prior_checksums="$A62_CHECKSUMS_SHA256" prior_amd64_archive="$A62_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A62_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A62_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A62_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A62_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A62_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A64_TAG" && "$COMPANION_VERSION" == "$A64_VERSION" ]]; then
  release_phase='A64' prior_phase='A63' prior_repository="$A63_REPOSITORY" prior_evidence_source='immutable A63 GitHub release' prior_tag="$A63_TAG" prior_version="$A63_VERSION" prior_commit="$A63_COMMIT_SHA" prior_release_id="$A63_RELEASE_ID" prior_tree="$A63_TREE_SHA"
  # A63 shipped the same shape as A62: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A63_TAG_OBJECT_SHA" prior_checksums="$A63_CHECKSUMS_SHA256" prior_amd64_archive="$A63_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A63_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A63_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A63_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A63_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A63_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A65_TAG" && "$COMPANION_VERSION" == "$A65_VERSION" ]]; then
  release_phase='A65' prior_phase='A64' prior_repository="$A64_REPOSITORY" prior_evidence_source='immutable A64 GitHub release' prior_tag="$A64_TAG" prior_version="$A64_VERSION" prior_commit="$A64_COMMIT_SHA" prior_release_id="$A64_RELEASE_ID" prior_tree="$A64_TREE_SHA"
  # A64 shipped the same shape as A63: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A64_TAG_OBJECT_SHA" prior_checksums="$A64_CHECKSUMS_SHA256" prior_amd64_archive="$A64_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A64_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A64_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A64_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A64_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A64_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A66_TAG" && "$COMPANION_VERSION" == "$A66_VERSION" ]]; then
  release_phase='A66' prior_phase='A65' prior_repository="$A65_REPOSITORY" prior_evidence_source='immutable A65 GitHub release' prior_tag="$A65_TAG" prior_version="$A65_VERSION" prior_commit="$A65_COMMIT_SHA" prior_release_id="$A65_RELEASE_ID" prior_tree="$A65_TREE_SHA"
  # A65 shipped the same shape as A64: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A65_TAG_OBJECT_SHA" prior_checksums="$A65_CHECKSUMS_SHA256" prior_amd64_archive="$A65_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A65_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A65_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A65_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A65_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A65_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A67_TAG" && "$COMPANION_VERSION" == "$A67_VERSION" ]]; then
  release_phase='A67' prior_phase='A66' prior_repository="$A66_REPOSITORY" prior_evidence_source='immutable A66 GitHub release' prior_tag="$A66_TAG" prior_version="$A66_VERSION" prior_commit="$A66_COMMIT_SHA" prior_release_id="$A66_RELEASE_ID" prior_tree="$A66_TREE_SHA"
  # A66 shipped the same shape as A65: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A66_TAG_OBJECT_SHA" prior_checksums="$A66_CHECKSUMS_SHA256" prior_amd64_archive="$A66_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A66_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A66_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A66_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A66_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A66_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A68_TAG" && "$COMPANION_VERSION" == "$A68_VERSION" ]]; then
  release_phase='A68' prior_phase='A67' prior_repository="$A67_REPOSITORY" prior_evidence_source='immutable A67 GitHub release' prior_tag="$A67_TAG" prior_version="$A67_VERSION" prior_commit="$A67_COMMIT_SHA" prior_release_id="$A67_RELEASE_ID" prior_tree="$A67_TREE_SHA"
  # A67 shipped the same shape as A66: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A67_TAG_OBJECT_SHA" prior_checksums="$A67_CHECKSUMS_SHA256" prior_amd64_archive="$A67_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A67_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A67_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A67_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A67_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A67_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A69_TAG" && "$COMPANION_VERSION" == "$A69_VERSION" ]]; then
  release_phase='A69' prior_phase='A68' prior_repository="$A68_REPOSITORY" prior_evidence_source='immutable A68 GitHub release' prior_tag="$A68_TAG" prior_version="$A68_VERSION" prior_commit="$A68_COMMIT_SHA" prior_release_id="$A68_RELEASE_ID" prior_tree="$A68_TREE_SHA"
  # A68 shipped the same shape as A67: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A68_TAG_OBJECT_SHA" prior_checksums="$A68_CHECKSUMS_SHA256" prior_amd64_archive="$A68_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A68_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A68_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A68_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A68_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A68_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A70_TAG" && "$COMPANION_VERSION" == "$A70_VERSION" ]]; then
  release_phase='A70' prior_phase='A69' prior_repository="$A69_REPOSITORY" prior_evidence_source='immutable A69 GitHub release' prior_tag="$A69_TAG" prior_version="$A69_VERSION" prior_commit="$A69_COMMIT_SHA" prior_release_id="$A69_RELEASE_ID" prior_tree="$A69_TREE_SHA"
  # A69 shipped the same shape as A68: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A69_TAG_OBJECT_SHA" prior_checksums="$A69_CHECKSUMS_SHA256" prior_amd64_archive="$A69_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A69_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A69_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A69_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A69_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A69_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A71_TAG" && "$COMPANION_VERSION" == "$A71_VERSION" ]]; then
  release_phase='A71' prior_phase='A70' prior_repository="$A70_REPOSITORY" prior_evidence_source='immutable A70 GitHub release' prior_tag="$A70_TAG" prior_version="$A70_VERSION" prior_commit="$A70_COMMIT_SHA" prior_release_id="$A70_RELEASE_ID" prior_tree="$A70_TREE_SHA"
  # A70 shipped the same shape as A69: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A70_TAG_OBJECT_SHA" prior_checksums="$A70_CHECKSUMS_SHA256" prior_amd64_archive="$A70_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A70_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A70_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A70_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A70_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A70_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A72_TAG" && "$COMPANION_VERSION" == "$A72_VERSION" ]]; then
  release_phase='A72' prior_phase='A71' prior_repository="$A71_REPOSITORY" prior_evidence_source='immutable A71 GitHub release' prior_tag="$A71_TAG" prior_version="$A71_VERSION" prior_commit="$A71_COMMIT_SHA" prior_release_id="$A71_RELEASE_ID" prior_tree="$A71_TREE_SHA"
  # A71 shipped the same shape as A70: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A71_TAG_OBJECT_SHA" prior_checksums="$A71_CHECKSUMS_SHA256" prior_amd64_archive="$A71_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A71_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A71_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A71_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A71_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A71_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A73_TAG" && "$COMPANION_VERSION" == "$A73_VERSION" ]]; then
  release_phase='A73' prior_phase='A72' prior_repository="$A72_REPOSITORY" prior_evidence_source='immutable A72 GitHub release' prior_tag="$A72_TAG" prior_version="$A72_VERSION" prior_commit="$A72_COMMIT_SHA" prior_release_id="$A72_RELEASE_ID" prior_tree="$A72_TREE_SHA"
  # A72 shipped the same shape as A71: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A72_TAG_OBJECT_SHA" prior_checksums="$A72_CHECKSUMS_SHA256" prior_amd64_archive="$A72_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A72_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A72_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A72_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A72_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A72_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A74_TAG" && "$COMPANION_VERSION" == "$A74_VERSION" ]]; then
  release_phase='A74' prior_phase='A73' prior_repository="$A73_REPOSITORY" prior_evidence_source='immutable A73 GitHub release' prior_tag="$A73_TAG" prior_version="$A73_VERSION" prior_commit="$A73_COMMIT_SHA" prior_release_id="$A73_RELEASE_ID" prior_tree="$A73_TREE_SHA"
  # A73 shipped the same shape as A72: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A73_TAG_OBJECT_SHA" prior_checksums="$A73_CHECKSUMS_SHA256" prior_amd64_archive="$A73_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A73_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A73_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A73_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A73_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A73_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A75_TAG" && "$COMPANION_VERSION" == "$A75_VERSION" ]]; then
  release_phase='A75' prior_phase='A74' prior_repository="$A74_REPOSITORY" prior_evidence_source='immutable A74 GitHub release' prior_tag="$A74_TAG" prior_version="$A74_VERSION" prior_commit="$A74_COMMIT_SHA" prior_release_id="$A74_RELEASE_ID" prior_tree="$A74_TREE_SHA"
  # A74 shipped the same shape as A73: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A74_TAG_OBJECT_SHA" prior_checksums="$A74_CHECKSUMS_SHA256" prior_amd64_archive="$A74_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A74_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A74_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A74_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A74_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A74_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A76_TAG" && "$COMPANION_VERSION" == "$A76_VERSION" ]]; then
  release_phase='A76' prior_phase='A75' prior_repository="$A75_REPOSITORY" prior_evidence_source='immutable A75 GitHub release' prior_tag="$A75_TAG" prior_version="$A75_VERSION" prior_commit="$A75_COMMIT_SHA" prior_release_id="$A75_RELEASE_ID" prior_tree="$A75_TREE_SHA"
  # A75 shipped the same shape as A74: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A75_TAG_OBJECT_SHA" prior_checksums="$A75_CHECKSUMS_SHA256" prior_amd64_archive="$A75_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A75_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A75_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A75_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A75_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A75_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A77_TAG" && "$COMPANION_VERSION" == "$A77_VERSION" ]]; then
  release_phase='A77' prior_phase='A76' prior_repository="$A76_REPOSITORY" prior_evidence_source='immutable A76 GitHub release' prior_tag="$A76_TAG" prior_version="$A76_VERSION" prior_commit="$A76_COMMIT_SHA" prior_release_id="$A76_RELEASE_ID" prior_tree="$A76_TREE_SHA"
  # A76 shipped the same shape as A75: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A76_TAG_OBJECT_SHA" prior_checksums="$A76_CHECKSUMS_SHA256" prior_amd64_archive="$A76_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A76_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A76_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A76_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A76_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A76_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A78_TAG" && "$COMPANION_VERSION" == "$A78_VERSION" ]]; then
  release_phase='A78' prior_phase='A77' prior_repository="$A77_REPOSITORY" prior_evidence_source='immutable A77 GitHub release' prior_tag="$A77_TAG" prior_version="$A77_VERSION" prior_commit="$A77_COMMIT_SHA" prior_release_id="$A77_RELEASE_ID" prior_tree="$A77_TREE_SHA"
  # A77 shipped the same shape as A76: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A77_TAG_OBJECT_SHA" prior_checksums="$A77_CHECKSUMS_SHA256" prior_amd64_archive="$A77_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A77_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A77_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A77_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A77_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A77_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A79_TAG" && "$COMPANION_VERSION" == "$A79_VERSION" ]]; then
  release_phase='A79' prior_phase='A78' prior_repository="$A78_REPOSITORY" prior_evidence_source='immutable A78 GitHub release' prior_tag="$A78_TAG" prior_version="$A78_VERSION" prior_commit="$A78_COMMIT_SHA" prior_release_id="$A78_RELEASE_ID" prior_tree="$A78_TREE_SHA"
  # A78 shipped the same shape as A77: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A78_TAG_OBJECT_SHA" prior_checksums="$A78_CHECKSUMS_SHA256" prior_amd64_archive="$A78_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A78_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A78_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A78_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A78_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A78_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A80_TAG" && "$COMPANION_VERSION" == "$A80_VERSION" ]]; then
  release_phase='A80' prior_phase='A79' prior_repository="$A79_REPOSITORY" prior_evidence_source='immutable A79 GitHub release' prior_tag="$A79_TAG" prior_version="$A79_VERSION" prior_commit="$A79_COMMIT_SHA" prior_release_id="$A79_RELEASE_ID" prior_tree="$A79_TREE_SHA"
  # A79 shipped the same shape as A78: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A79_TAG_OBJECT_SHA" prior_checksums="$A79_CHECKSUMS_SHA256" prior_amd64_archive="$A79_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A79_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A79_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A79_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A79_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A79_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A81_TAG" && "$COMPANION_VERSION" == "$A81_VERSION" ]]; then
  release_phase='A81' prior_phase='A80' prior_repository="$A80_REPOSITORY" prior_evidence_source='immutable A80 GitHub release' prior_tag="$A80_TAG" prior_version="$A80_VERSION" prior_commit="$A80_COMMIT_SHA" prior_release_id="$A80_RELEASE_ID" prior_tree="$A80_TREE_SHA"
  # A80 shipped the same shape as A79: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A80_TAG_OBJECT_SHA" prior_checksums="$A80_CHECKSUMS_SHA256" prior_amd64_archive="$A80_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A80_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A80_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A80_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A80_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A80_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A82_TAG" && "$COMPANION_VERSION" == "$A82_VERSION" ]]; then
  release_phase='A82' prior_phase='A81' prior_repository="$A81_REPOSITORY" prior_evidence_source='immutable A81 GitHub release' prior_tag="$A81_TAG" prior_version="$A81_VERSION" prior_commit="$A81_COMMIT_SHA" prior_release_id="$A81_RELEASE_ID" prior_tree="$A81_TREE_SHA"
  # A81 shipped the same shape as A80: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A81_TAG_OBJECT_SHA" prior_checksums="$A81_CHECKSUMS_SHA256" prior_amd64_archive="$A81_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A81_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A81_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A81_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A81_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A81_ARM64_MANIFEST_SHA256"
elif [[ "$GITHUB_REF_NAME" == "$A83_TAG" && "$COMPANION_VERSION" == "$A83_VERSION" ]]; then
  release_phase='A83' prior_phase='A82' prior_repository="$A82_REPOSITORY" prior_evidence_source='immutable A82 GitHub release' prior_tag="$A82_TAG" prior_version="$A82_VERSION" prior_commit="$A82_COMMIT_SHA" prior_release_id="$A82_RELEASE_ID" prior_tree="$A82_TREE_SHA"
  # A82 shipped the same shape as A81: four archives, checksums, and the
  # companion manifest inside each darwin bundle.
  prior_tag_object="$A82_TAG_OBJECT_SHA" prior_checksums="$A82_CHECKSUMS_SHA256" prior_amd64_archive="$A82_AMD64_ARCHIVE_SHA256" prior_arm64_archive="$A82_ARM64_ARCHIVE_SHA256" prior_linux_amd64_archive="$A82_LINUX_AMD64_ARCHIVE_SHA256" prior_linux_arm64_archive="$A82_LINUX_ARM64_ARCHIVE_SHA256" prior_amd64_manifest="$A82_AMD64_MANIFEST_SHA256" prior_arm64_manifest="$A82_ARM64_MANIFEST_SHA256"
else
  fail prior_release_identity_mismatch 'release is outside the frozen A0/A1/A2/A3/A4/A5/A6/A7/A8/A9/A10/A11/A12/A13/A14/A15/A16/A17/A18/A19/A20/A21/A22/A23/A24/A25/A26/A27/A28/A29/A30/A31/A32/A33/A34/A35/A36/A37/A38/A39/A40/A41/A42/A43/A44/A45/A46/A47/A48/A49/A50/A51/A52/A53/A54/A55/A56/A57/A58/A59/A60/A61/A62/A63/A64/A65/A66/A67/A68/A69/A70/A71/A72/A73/A74/A75/A76/A77/A78/A79/A80/A81/A82/A83 policy'
fi
