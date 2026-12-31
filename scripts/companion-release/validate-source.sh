#!/usr/bin/env bash
set -euo pipefail

validator_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd) ||
  { printf 'companion release source: %s\n' 'cannot resolve the source validator directory' >&2; exit 1; }
ancestry_pins="$validator_dir/validate-source-ancestry-pins.sh"
[[ -f "$ancestry_pins" && ! -L "$ancestry_pins" ]] ||
  { printf 'companion release source: %s\n' 'ancestry pin source is missing or unsafe' >&2; exit 1; }
# shellcheck source=validate-source-ancestry-pins.sh
source "$ancestry_pins"
readonly A60_A59_ANCESTOR_SHA='35c21b0210798931ebbbae8b950594d9906f9c97'
readonly A61_A60_ANCESTOR_SHA='dd0e88f4038027259e7dbf5c68061876203929eb'
readonly A62_A61_ANCESTOR_SHA='8b7cfc7e0d38a152ddbaf7ecb3840bf0b16a8ba8'
readonly A63_A62_ANCESTOR_SHA='1a988119a2f0d19a635dce08d1832025ea4fb84c'
readonly A64_A63_ANCESTOR_SHA='b626e000ad0254488fe2a74b6b22106d5efbb27b'
readonly A65_A64_ANCESTOR_SHA='9c36a402b8133367f0b7907f518ec191a752f1f5'
readonly A66_A65_ANCESTOR_SHA='e939df5cbe63909e6946eea9a8aa69b01ede065f'
readonly A67_A66_ANCESTOR_SHA='4d0d290de85d7c7b471945ec2e8ae61d340b0b00'
readonly A68_A67_ANCESTOR_SHA='ce5b261582ea97f9e614169b2619db417b6d5b5e'
readonly A69_A68_ANCESTOR_SHA='35db41d307840f77562902f41719e412c092210c'
readonly A70_A69_ANCESTOR_SHA='bfbca9318b3fdd144245aa40e142fc7391c0f560'
readonly A71_A70_ANCESTOR_SHA='4daf821907fc60a8a30647255a0642dbfaa77f50'
readonly A72_A71_ANCESTOR_SHA='e59d733b8e0bd0b23e1cbccdf603a05b99262e66'
readonly A73_A72_ANCESTOR_SHA='f4ba1f0b3969a6f18d08302690ab36c207f0324f'
readonly A74_A73_ANCESTOR_SHA='fa7eb85af6c0f672e0fec3d1de78abb9caf9de8b'
readonly A75_A74_ANCESTOR_SHA='41b4c3f8f69323c3d494371b8738cc41642998f1'
readonly A76_A75_ANCESTOR_SHA='1baa4ddf8125a0bc552b636c0ba87593b3ccbdc9'
readonly A77_A76_ANCESTOR_SHA='9bf77f0b33210b82170ac86f0d248969c207e231'
readonly A78_A77_ANCESTOR_SHA='6626204f139b256f4e997fe4971fa10376abca8d'
readonly A79_A78_ANCESTOR_SHA='baf8ce2b87b75a579b6a213ccba057eb733c9f0c'
readonly A80_A79_ANCESTOR_SHA='7a43a6d6fdc147b2a1e7a6062c6bf9bac7216d1d'
readonly A81_A80_ANCESTOR_SHA='0895ac228325b6caf59752a2d35b20e74f3a3ddc'
readonly A82_A81_ANCESTOR_SHA='7d63c9063b4ad108602719c9f2d440e68b36d2f4'

fail() {
  printf 'companion release source: %s\n' "$1" >&2
  exit 1
}

for name in GITHUB_REF_NAME GITHUB_REF_TYPE GITHUB_SHA GITHUB_OUTPUT; do
  [[ -n "${!name-}" ]] || fail "required environment variable ${name} is missing"
done

case "$GITHUB_REF_NAME" in
  v0.50.69) release_phase='A0' ;;
  v0.50.70) release_phase='A1' ;;
  v0.50.71) release_phase='A2' ;;
  v0.50.72) release_phase='A3' ;;
  v0.50.73) release_phase='A4' ;;
  v0.50.74) release_phase='A5' ;;
  v0.50.77) release_phase='A6' ;;
  v0.50.78) release_phase='A7' ;;
  v0.50.79) release_phase='A8' ;;
  v0.50.80) release_phase='A9' ;;
  v0.50.81) release_phase='A10' ;;
  v0.50.82) release_phase='A11' ;;
  v0.50.83) release_phase='A12' ;;
  v0.50.84) release_phase='A13' ;;
  v0.50.85) release_phase='A14' ;;
  v0.50.86) release_phase='A15' ;;
  v0.50.87) release_phase='A16' ;;
  v0.50.88) release_phase='A17' ;;
  v0.50.89) release_phase='A18' ;;
  v0.50.90) release_phase='A19' ;;
  v0.50.91) release_phase='A20' ;;
  v0.50.92) release_phase='A21' ;;
  v0.50.109) release_phase='A22' ;;
  v0.50.111) release_phase='A23' ;;
  v0.50.113) release_phase='A24' ;;
  v0.50.114) release_phase='A25' ;;
  v0.50.115) release_phase='A26' ;;
  v0.50.116) release_phase='A27' ;;
  v0.50.117) release_phase='A28' ;;
  v0.50.118) release_phase='A29' ;;
  v0.50.119) release_phase='A30' ;;
  v0.50.120) release_phase='A31' ;;
  v0.50.121) release_phase='A32' ;;
  v0.50.122) release_phase='A33' ;;
  v0.50.123) release_phase='A34' ;;
  v0.50.125) release_phase='A35' ;;
  v0.50.127) release_phase='A36' ;;
  v0.50.128) release_phase='A37' ;;
  v0.50.131) release_phase='A38' ;;
  v0.50.132) release_phase='A39' ;;
  v0.50.133) release_phase='A40' ;;
  v0.51.0) release_phase='A41' ;;
  v0.51.1) release_phase='A42' ;;
  v0.51.2) release_phase='A43' ;;
  v0.51.3) release_phase='A44' ;;
  v0.51.4) release_phase='A45' ;;
  v0.51.5) release_phase='A46' ;;
  v0.51.6) release_phase='A47' ;;
  v0.51.7) release_phase='A48' ;;
  v0.51.8) release_phase='A49' ;;
  v0.51.9) release_phase='A50' ;;
  v0.51.10) release_phase='A51' ;;
  v0.52.0) release_phase='A52' ;;
  v0.53.0) release_phase='A53' ;;
  v0.54.0) release_phase='A54' ;;
  v0.55.0) release_phase='A55' ;;
  v0.56.0) release_phase='A56' ;;
  v0.57.0) release_phase='A57' ;;
  v0.58.0) release_phase='A58' ;;
  v0.59.0) release_phase='A59' ;;
  v0.60.0) release_phase='A60' ;;
  v0.60.1) release_phase='A61' ;;
  v0.60.2) release_phase='A62' ;;
  v0.60.3) release_phase='A63' ;;
  v0.60.4) release_phase='A64' ;;
  v0.60.5) release_phase='A65' ;;
  v0.60.6) release_phase='A66' ;;
  v0.60.7) release_phase='A67' ;;
  v0.60.8) release_phase='A68' ;;
  v0.60.9) release_phase='A69' ;;
  v0.61.0) release_phase='A70' ;;
  v0.62.0) release_phase='A71' ;;
  v0.63.0) release_phase='A72' ;;
  v0.64.0) release_phase='A73' ;;
  v0.65.0) release_phase='A74' ;;
  v0.66.0) release_phase='A75' ;;
  v0.67.0) release_phase='A76' ;;
  v0.68.0) release_phase='A77' ;;
  v0.68.1) release_phase='A78' ;;
  v0.68.2) release_phase='A79' ;;
  v0.69.0) release_phase='A80' ;;
  v0.70.0) release_phase='A81' ;;
  v0.71.0) release_phase='A82' ;;
  *) fail 'release tag is outside the frozen A0/A1/A2/A3/A4/A5/A6/A7/A8/A9/A10/A11/A12/A13/A14/A15/A16/A17/A18/A19/A20/A21/A22/A23/A24/A25/A26/A27/A28/A29/A30/A31/A32/A33/A34/A35/A36/A37/A38/A39/A40/A41/A42/A43/A44/A45/A46/A47/A48/A49/A50/A51/A52/A53/A54/A55/A56/A57/A58/A59/A60/A61/A62/A63/A64/A65/A66/A67/A68/A69/A70/A71/A72/A73/A74/A75/A76/A77/A78/A79/A80/A81/A82 policy' ;;
esac
[[ "$GITHUB_REF_TYPE" == 'tag' ]] || fail 'release ref is not a tag'
[[ "$GITHUB_SHA" =~ ^[0-9a-f]{40}$ ]] || fail 'source commit is not exact 40-hex'

head_commit=$(git rev-parse --verify 'HEAD^{commit}') \
  || fail 'cannot resolve checked-out source commit'
tag_commit=$(git rev-parse --verify "${GITHUB_REF_NAME}^{commit}") \
  || fail 'cannot resolve release tag commit'
[[ "$head_commit" == "$GITHUB_SHA" && "$tag_commit" == "$GITHUB_SHA" ]] \
  || fail 'checked-out source, tag, and release commit differ'
source_tree=$(git rev-parse --verify 'HEAD^{tree}') \
  || fail 'cannot resolve checked-out source tree'

if [[ "$release_phase" == 'A2' || "$release_phase" == 'A3' || "$release_phase" == 'A4' || "$release_phase" == 'A5' || "$release_phase" == 'A6' || "$release_phase" == 'A7' || "$release_phase" == 'A8' || "$release_phase" == 'A9' || "$release_phase" == 'A10' || "$release_phase" == 'A11' || "$release_phase" == 'A12' || "$release_phase" == 'A13' || "$release_phase" == 'A14' || "$release_phase" == 'A15' || "$release_phase" == 'A16' || "$release_phase" == 'A17' || "$release_phase" == 'A18' || "$release_phase" == 'A19' || "$release_phase" == 'A20' || "$release_phase" == 'A21' || "$release_phase" == 'A22' || "$release_phase" == 'A23' || "$release_phase" == 'A24' || "$release_phase" == 'A25' || "$release_phase" == 'A26' || "$release_phase" == 'A27' || "$release_phase" == 'A28' || "$release_phase" == 'A29' || "$release_phase" == 'A30' || "$release_phase" == 'A31' || "$release_phase" == 'A32' || "$release_phase" == 'A33' || "$release_phase" == 'A34' || "$release_phase" == 'A35' || "$release_phase" == 'A36' || "$release_phase" == 'A37' || "$release_phase" == 'A38' || "$release_phase" == 'A39' || "$release_phase" == 'A40' || "$release_phase" == 'A41' || "$release_phase" == 'A42' || "$release_phase" == 'A43' || "$release_phase" == 'A44' || "$release_phase" == 'A45' || "$release_phase" == 'A46' || "$release_phase" == 'A47' || "$release_phase" == 'A48' || "$release_phase" == 'A49' || "$release_phase" == 'A50' || "$release_phase" == 'A51' || "$release_phase" == 'A52' || "$release_phase" == 'A53' || "$release_phase" == 'A54' || "$release_phase" == 'A55' || "$release_phase" == 'A56' || "$release_phase" == 'A57' || "$release_phase" == 'A58' || "$release_phase" == 'A59' || "$release_phase" == 'A60' || "$release_phase" == 'A61' || "$release_phase" == 'A62' || "$release_phase" == 'A63' || "$release_phase" == 'A64' || "$release_phase" == 'A65' || "$release_phase" == 'A66' || "$release_phase" == 'A67' || "$release_phase" == 'A68' || "$release_phase" == 'A69' || "$release_phase" == 'A70' || "$release_phase" == 'A71' || "$release_phase" == 'A72' || "$release_phase" == 'A73' || "$release_phase" == 'A74' || "$release_phase" == 'A75' || "$release_phase" == 'A76' || "$release_phase" == 'A77' || "$release_phase" == 'A78' || "$release_phase" == 'A79' || "$release_phase" == 'A80' || "$release_phase" == 'A81' || "$release_phase" == 'A82' ]]; then
  tag_object_type=$(git cat-file -t "refs/tags/$GITHUB_REF_NAME" 2>/dev/null) \
    || fail "cannot resolve exact ${release_phase} tag object"
  [[ "$tag_object_type" == 'tag' ]] \
    || fail "${release_phase} release tag must be annotated"
  tag_header_identity=$(git cat-file tag "refs/tags/$GITHUB_REF_NAME" | awk '
    NF == 0 { exit }
    $1 == "object" { objects++; object = $2 }
    $1 == "type" { types++; type = $2 }
    $1 == "tag" { tags++; tag = $2 }
    END { printf "%d:%s\t%d:%s\t%d:%s", objects, object, types, type, tags, tag }
  ') || fail "${release_phase} annotated tag headers are unavailable"
  expected_tag_headers="1:${GITHUB_SHA}"$'\t''1:commit'$'\t'"1:${GITHUB_REF_NAME}"
  [[ "$tag_header_identity" == "$expected_tag_headers" ]] ||
    fail "${release_phase} annotated tag object, type, or name headers differ"
  # Every phase after A1 must contain its direct predecessor's immutable source
  # commit; A2 also has to contain the integrated main base.
  case "$release_phase" in
    A2) git merge-base --is-ancestor "$A2_A1_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A2 source does not contain the immutable A1 release'
      git merge-base --is-ancestor "$A2_MAIN_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A2 source does not contain the integrated main base' ;;
    A3) git merge-base --is-ancestor "$A3_A2_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A3 source does not contain the immutable A2 release' ;;
    A4) git merge-base --is-ancestor "$A4_A3_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A4 source does not contain the immutable A3 release' ;;
    A5) git merge-base --is-ancestor "$A5_A4_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A5 source does not contain the immutable A4 release' ;;
    A6) git merge-base --is-ancestor "$A6_A5_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A6 source does not contain the immutable A5 release' ;;
    A7) git merge-base --is-ancestor "$A7_A6_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A7 source does not contain the immutable A6 release' ;;
    A8) git merge-base --is-ancestor "$A8_A7_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A8 source does not contain the immutable A7 release' ;;
    A9) git merge-base --is-ancestor "$A9_A8_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A9 source does not contain the immutable A8 release' ;;
    A10) git merge-base --is-ancestor "$A10_A9_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A10 source does not contain the immutable A9 release' ;;
    A11) git merge-base --is-ancestor "$A11_A10_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A11 source does not contain the immutable A10 release' ;;
    A12) git merge-base --is-ancestor "$A12_A11_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A12 source does not contain the immutable A11 release' ;;
    A13) git merge-base --is-ancestor "$A13_A12_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A13 source does not contain the immutable A12 release' ;;
    A14) git merge-base --is-ancestor "$A14_A13_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A14 source does not contain the immutable A13 release' ;;
    A15) git merge-base --is-ancestor "$A15_A14_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A15 source does not contain the immutable A14 release' ;;
    A16) git merge-base --is-ancestor "$A16_A15_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A16 source does not contain the immutable A15 release' ;;
    A17) git merge-base --is-ancestor "$A17_A16_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A17 source does not contain the immutable A16 release' ;;
    A18) git merge-base --is-ancestor "$A18_A17_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A18 source does not contain the immutable A17 release' ;;
    A19) git merge-base --is-ancestor "$A19_A18_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A19 source does not contain the immutable A18 release' ;;
    A20) git merge-base --is-ancestor "$A20_A19_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A20 source does not contain the immutable A19 release' ;;
    A21) git merge-base --is-ancestor "$A21_A20_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A21 source does not contain the immutable A20 release' ;;
    A22) git merge-base --is-ancestor "$A22_A21_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A22 source does not contain the immutable A21 release' ;;
    A23) git merge-base --is-ancestor "$A23_A22_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A23 source does not contain the immutable A22 release' ;;
    A24) git merge-base --is-ancestor "$A24_A23_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A24 source does not contain the immutable A23 release' ;;
    A25) git merge-base --is-ancestor "$A25_A24_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A25 source does not contain the immutable A24 release' ;;
    A26) git merge-base --is-ancestor "$A26_A25_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A26 source does not contain the immutable A25 release' ;;
    A27) git merge-base --is-ancestor "$A27_A26_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A27 source does not contain the immutable A26 release' ;;
    A28) git merge-base --is-ancestor "$A28_A27_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A28 source does not contain the immutable A27 release' ;;
    A29) git merge-base --is-ancestor "$A29_A28_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A29 source does not contain the immutable A28 release' ;;
    A30) git merge-base --is-ancestor "$A30_A29_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A30 source does not contain the immutable A29 release' ;;
    A31) git merge-base --is-ancestor "$A31_A30_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A31 source does not contain the immutable A30 release' ;;
    A32) git merge-base --is-ancestor "$A32_A31_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A32 source does not contain the immutable A31 release' ;;
    A33) git merge-base --is-ancestor "$A33_A32_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A33 source does not contain the immutable A32 release' ;;
    A34) git merge-base --is-ancestor "$A34_A33_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A34 source does not contain the immutable A33 release' ;;
    A35) git merge-base --is-ancestor "$A35_A34_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A35 source does not contain the immutable A34 release' ;;
    A36) git merge-base --is-ancestor "$A36_A35_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A36 source does not contain the immutable A35 release' ;;
    A37) git merge-base --is-ancestor "$A37_A36_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A37 source does not contain the immutable A36 release' ;;
    A38) git merge-base --is-ancestor "$A38_A37_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A38 source does not contain the immutable A37 release' ;;
    A39) git merge-base --is-ancestor "$A39_A38_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A39 source does not contain the immutable A38 release' ;;
    A40) git merge-base --is-ancestor "$A40_A39_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A40 source does not contain the immutable A39 release' ;;
    A41) git merge-base --is-ancestor "$A41_A40_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A41 source does not contain the immutable A40 release' ;;
    A42) git merge-base --is-ancestor "$A42_A41_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A42 source does not contain the immutable A41 release' ;;
    A43) git merge-base --is-ancestor "$A43_A42_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A43 source does not contain the immutable A42 release' ;;
    A44) git merge-base --is-ancestor "$A44_A43_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A44 source does not contain the immutable A43 release' ;;
    A45) git merge-base --is-ancestor "$A45_A44_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A45 source does not contain the immutable A44 release' ;;
    A46) git merge-base --is-ancestor "$A46_A45_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A46 source does not contain the immutable A45 release' ;;
    A47) git merge-base --is-ancestor "$A47_A46_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A47 source does not contain the immutable A46 release' ;;
    A48) git merge-base --is-ancestor "$A48_A47_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A48 source does not contain the immutable A47 release' ;;
    A49) git merge-base --is-ancestor "$A49_A48_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A49 source does not contain the immutable A48 release' ;;
    A50) git merge-base --is-ancestor "$A50_A49_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A50 source does not contain the immutable A49 release' ;;
    A51) git merge-base --is-ancestor "$A51_A50_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A51 source does not contain the immutable A50 release' ;;
    A52) git merge-base --is-ancestor "$A52_A51_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A52 source does not contain the immutable A51 release' ;;
    A53) git merge-base --is-ancestor "$A53_A52_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A53 source does not contain the immutable A52 release' ;;
    A54) git merge-base --is-ancestor "$A54_A53_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A54 source does not contain the immutable A53 release' ;;
    A55) git merge-base --is-ancestor "$A55_A54_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A55 source does not contain the immutable A54 release' ;;
    A56) git merge-base --is-ancestor "$A56_A55_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A56 source does not contain the immutable A55 release' ;;
    A57) git merge-base --is-ancestor "$A57_A56_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A57 source does not contain the immutable A56 release' ;;
    A58) git merge-base --is-ancestor "$A58_A57_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A58 source does not contain the immutable A57 release' ;;
    A59) git merge-base --is-ancestor "$A59_A58_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A59 source does not contain the immutable A58 release' ;;
    A60) git merge-base --is-ancestor "$A60_A59_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A60 source does not contain the immutable A59 release' ;;
    A61) git merge-base --is-ancestor "$A61_A60_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A61 source does not contain the immutable A60 release' ;;
    A62) git merge-base --is-ancestor "$A62_A61_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A62 source does not contain the immutable A61 release' ;;
    A63) git merge-base --is-ancestor "$A63_A62_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A63 source does not contain the immutable A62 release' ;;
    A64) git merge-base --is-ancestor "$A64_A63_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A64 source does not contain the immutable A63 release' ;;
    A65) git merge-base --is-ancestor "$A65_A64_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A65 source does not contain the immutable A64 release' ;;
    A66) git merge-base --is-ancestor "$A66_A65_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A66 source does not contain the immutable A65 release' ;;
    A67) git merge-base --is-ancestor "$A67_A66_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A67 source does not contain the immutable A66 release' ;;
    A68) git merge-base --is-ancestor "$A68_A67_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A68 source does not contain the immutable A67 release' ;;
    A69) git merge-base --is-ancestor "$A69_A68_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A69 source does not contain the immutable A68 release' ;;
    A70) git merge-base --is-ancestor "$A70_A69_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A70 source does not contain the immutable A69 release' ;;
    A71) git merge-base --is-ancestor "$A71_A70_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A71 source does not contain the immutable A70 release' ;;
    A72) git merge-base --is-ancestor "$A72_A71_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A72 source does not contain the immutable A71 release' ;;
    A73) git merge-base --is-ancestor "$A73_A72_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A73 source does not contain the immutable A72 release' ;;
    A74) git merge-base --is-ancestor "$A74_A73_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A74 source does not contain the immutable A73 release' ;;
    A75) git merge-base --is-ancestor "$A75_A74_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A75 source does not contain the immutable A74 release' ;;
    A76) git merge-base --is-ancestor "$A76_A75_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A76 source does not contain the immutable A75 release' ;;
    A77) git merge-base --is-ancestor "$A77_A76_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A77 source does not contain the immutable A76 release' ;;
    A78) git merge-base --is-ancestor "$A78_A77_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A78 source does not contain the immutable A77 release' ;;
    A79) git merge-base --is-ancestor "$A79_A78_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A79 source does not contain the immutable A78 release' ;;
    A80) git merge-base --is-ancestor "$A80_A79_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A80 source does not contain the immutable A79 release' ;;
    A81) git merge-base --is-ancestor "$A81_A80_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A81 source does not contain the immutable A80 release' ;;
    A82) git merge-base --is-ancestor "$A82_A81_ANCESTOR_SHA" "$GITHUB_SHA" >/dev/null 2>&1 || fail 'A82 source does not contain the immutable A81 release' ;;
    *) fail "${release_phase} predecessor ancestry pin is not provisioned" ;;
  esac
  # A24 signs with R2 like its predecessors. An earlier commit removed it from
  # this list on the belief that R2 was destroyed; the key was found intact in
  # the operator's release-key store, so the guarantee continues unbroken.
  if [[ "$release_phase" == 'A22' || "$release_phase" == 'A23' ||
        "$release_phase" == 'A24' || "$release_phase" == 'A25' ||
        "$release_phase" == 'A26' || "$release_phase" == 'A27' ||
        "$release_phase" == 'A28' || "$release_phase" == 'A29' ||
        "$release_phase" == 'A30' || "$release_phase" == 'A31' ||
        "$release_phase" == 'A32' || "$release_phase" == 'A33' ||
        "$release_phase" == 'A34' || "$release_phase" == 'A35' || "$release_phase" == 'A36' || "$release_phase" == 'A37' || "$release_phase" == 'A38' || "$release_phase" == 'A39' || "$release_phase" == 'A40' || "$release_phase" == 'A41' || "$release_phase" == 'A42' || "$release_phase" == 'A43' || "$release_phase" == 'A44' || "$release_phase" == 'A45' || "$release_phase" == 'A46' || "$release_phase" == 'A47' || "$release_phase" == 'A48' || "$release_phase" == 'A49' || "$release_phase" == 'A50' || "$release_phase" == 'A51' || "$release_phase" == 'A52' || "$release_phase" == 'A53' || "$release_phase" == 'A54' || "$release_phase" == 'A55' || "$release_phase" == 'A56' || "$release_phase" == 'A57' || "$release_phase" == 'A58' || "$release_phase" == 'A59' || "$release_phase" == 'A60' || "$release_phase" == 'A61' || "$release_phase" == 'A62' || "$release_phase" == 'A63' || "$release_phase" == 'A64' || "$release_phase" == 'A65' || "$release_phase" == 'A66' || "$release_phase" == 'A67' || "$release_phase" == 'A68' || "$release_phase" == 'A69' || "$release_phase" == 'A70' || "$release_phase" == 'A71' || "$release_phase" == 'A72' || "$release_phase" == 'A73' || "$release_phase" == 'A74' || "$release_phase" == 'A75' || "$release_phase" == 'A76' || "$release_phase" == 'A77' || "$release_phase" == 'A78' || "$release_phase" == 'A79' || "$release_phase" == 'A80' || "$release_phase" == 'A81' || "$release_phase" == 'A82' ]]; then
    if [[ "$release_phase" == 'A22' &&
          "${COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED-0}" == '1' ]]; then
      [[ "${ADK_KEY_ROTATION_VERIFIED-}" == '1' ]] ||
        fail 'A22 R2 tag verification requires an independently verified rotation sidecar'
    fi
    case "${COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED-0}" in
      0) ;;
      1)
        script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd) ||
          fail 'cannot resolve release signer trust root'
        tag_public_key="$script_dir/release-tag-signing-2026-q3-r2.pub"
        tag_fingerprint="$script_dir/release-tag-signing-2026-q3-r2.fingerprint"
        [[ -f "$tag_public_key" && ! -L "$tag_public_key" &&
           -f "$tag_fingerprint" && ! -L "$tag_fingerprint" ]] ||
          fail 'R2 release signer trust root is missing or unsafe'
        expected_fingerprint=$(<"$tag_fingerprint")
        [[ "$expected_fingerprint" == 'SHA256:7FISPXCi8p7cFEdh4Fcyyp8RPQbXYZwmo3Mxi5+YjrQ' &&
           "$(ssh-keygen -lf "$tag_public_key" -E sha256 | awk '{print $2}')" == "$expected_fingerprint" ]] ||
          fail 'R2 release signer trust root fingerprint differs'
        allowed_signers=$(mktemp "${TMPDIR:-/tmp}/adk-release-tag-signers.XXXXXX") ||
          fail 'cannot create release tag verifier state'
        trap 'rm -f -- "$allowed_signers"' EXIT
        awk 'NF >= 2 { print "autopus-adk-release-tag " $1 " " $2; exit }' \
          "$tag_public_key" >"$allowed_signers"
        chmod 0600 "$allowed_signers"
        git -c gpg.format=ssh -c gpg.ssh.allowedSignersFile="$allowed_signers" \
          verify-tag "refs/tags/$GITHUB_REF_NAME" >/dev/null ||
          fail "${release_phase} release tag signature or R2 signer differs"
        rm -f -- "$allowed_signers"
        trap - EXIT
        ;;
      *) fail 'COMPANION_RELEASE_TAG_SIGNATURE_REQUIRED must be 0 or 1' ;;
    esac
  fi
  case "${COMPANION_SOURCE_PIN_REQUIRED-0}" in
    0) ;;
    1)
      for name in COMPANION_APPROVED_SOURCE_COMMIT COMPANION_APPROVED_SOURCE_TREE; do
        [[ -n "${!name-}" ]] || fail "required approved source pin ${name} is missing"
        [[ "${!name}" =~ ^[0-9a-f]{40}$ ]] || fail "approved source pin ${name} is malformed"
      done
      [[ "$GITHUB_SHA" == "$COMPANION_APPROVED_SOURCE_COMMIT" ]] \
        || fail 'release commit differs from the approved exact source commit'
      [[ "$source_tree" == "$COMPANION_APPROVED_SOURCE_TREE" ]] \
        || fail 'release tree differs from the approved exact source tree'
      ;;
    *) fail 'COMPANION_SOURCE_PIN_REQUIRED must be 0 or 1' ;;
  esac
fi

printf 'release-phase=%s\nsource-commit=%s\nsource-tree=%s\n' \
  "$release_phase" "$GITHUB_SHA" "$source_tree" \
  >>"$GITHUB_OUTPUT"
