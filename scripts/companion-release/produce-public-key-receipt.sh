#!/usr/bin/env bash

[[ "${BASH_SOURCE[0]}" != "$0" ]] || {
  printf 'companion release: public key receipt helper must be sourced\n' >&2
  exit 1
}

# @AX:ANCHOR [AUTO]: Keep every shipped tag/version pair in one exact receipt-phase resolver.
# @AX:REASON [AUTO]: The producer must reject mixed or unknown release coordinates before signing artifacts.
# 릴리즈 좌표의 단일 원본이다. 각 행은 "<tag> <version> <phase>"이며, 새 릴리즈는 여기에 한 행만 더한다.
# 세 열은 한 행 안에서만 짝지어지므로, tag와 version이 섞인 조합은 어떤 행과도 일치하지 않는다.
readonly PUBLIC_KEY_RECEIPT_RELEASE_COORDINATES='
v0.50.69 0.50.69 A0
v0.50.70 0.50.70 A1
v0.50.71 0.50.71 A2
v0.50.72 0.50.72 A3
v0.50.73 0.50.73 A4
v0.50.74 0.50.74 A5
v0.50.77 0.50.77 A6
v0.50.78 0.50.78 A7
v0.50.79 0.50.79 A8
v0.50.80 0.50.80 A9
v0.50.81 0.50.81 A10
v0.50.82 0.50.82 A11
v0.50.83 0.50.83 A12
v0.50.84 0.50.84 A13
v0.50.85 0.50.85 A14
v0.50.86 0.50.86 A15
v0.50.87 0.50.87 A16
v0.50.88 0.50.88 A17
v0.50.89 0.50.89 A18
v0.50.90 0.50.90 A19
v0.50.91 0.50.91 A20
v0.50.92 0.50.92 A21
v0.50.109 0.50.109 A22
v0.50.111 0.50.111 A23
v0.50.113 0.50.113 A24
v0.50.114 0.50.114 A25
v0.50.115 0.50.115 A26
v0.50.116 0.50.116 A27
v0.50.117 0.50.117 A28
v0.50.118 0.50.118 A29
v0.50.119 0.50.119 A30
v0.50.120 0.50.120 A31
v0.50.121 0.50.121 A32
v0.50.122 0.50.122 A33
v0.50.123 0.50.123 A34
v0.50.125 0.50.125 A35
v0.50.127 0.50.127 A36
v0.50.128 0.50.128 A37
v0.50.131 0.50.131 A38
v0.50.132 0.50.132 A39
v0.50.133 0.50.133 A40
v0.51.0 0.51.0 A41
v0.51.1 0.51.1 A42
v0.51.2 0.51.2 A43
v0.51.3 0.51.3 A44
v0.51.4 0.51.4 A45
v0.51.5 0.51.5 A46
v0.51.6 0.51.6 A47
v0.51.7 0.51.7 A48
v0.51.8 0.51.8 A49
v0.51.9 0.51.9 A50
v0.51.10 0.51.10 A51
v0.52.0 0.52.0 A52
v0.53.0 0.53.0 A53
v0.54.0 0.54.0 A54
v0.55.0 0.55.0 A55
v0.56.0 0.56.0 A56
v0.57.0 0.57.0 A57
v0.58.0 0.58.0 A58
v0.59.0 0.59.0 A59
v0.60.0 0.60.0 A60
v0.60.1 0.60.1 A61
v0.60.2 0.60.2 A62
v0.60.3 0.60.3 A63
v0.60.4 0.60.4 A64
v0.60.5 0.60.5 A65
v0.60.6 0.60.6 A66
v0.60.7 0.60.7 A67
v0.60.8 0.60.8 A68
v0.60.9 0.60.9 A69
v0.61.0 0.61.0 A70
v0.62.0 0.62.0 A71
v0.63.0 0.63.0 A72
v0.64.0 0.64.0 A73
v0.65.0 0.65.0 A74
v0.66.0 0.66.0 A75
v0.67.0 0.67.0 A76
v0.68.0 0.68.0 A77
v0.68.1 0.68.1 A78
v0.68.2 0.68.2 A79
v0.69.0 0.69.0 A80
v0.70.0 0.70.0 A81
v0.71.0 0.71.0 A82
v0.72.0 0.72.0 A83
'

resolve_public_key_receipt_release_phase() {
  local coordinate_tag coordinate_version coordinate_phase
  release_phase=''
  while read -r coordinate_tag coordinate_version coordinate_phase; do
    [[ -n "$coordinate_tag" ]] || continue
    [[ "$GITHUB_REF_NAME" == "$coordinate_tag" && "$COMPANION_VERSION" == "$coordinate_version" ]] \
      || continue
    release_phase="$coordinate_phase"
    break
  done <<<"$PUBLIC_KEY_RECEIPT_RELEASE_COORDINATES"
  [[ -n "$release_phase" ]] || fail 'public_key_receipt_release_identity_mismatch'
}

produce_public_key_receipt_bundle() {
  local artifact_path=$1
  local manifest_path=$2
  local signature_path=$3
  local public_key_bundle_path=$4
  local signing_key_digest_before=$5
  local release_phase=$6
  local bundle_entry_count entry signing_key_digest_after
  local -a public_key_receipt_args

  public_key_receipt_args=(companion-manifest public-key-receipt
    --key-file "$COMPANION_SIGNING_KEY_FILE"
    --bundle-output "$public_key_bundle_path"
    --key-id "$COMPANION_KEY_ID"
    --issued-at "$COMPANION_PUBLIC_KEY_RECEIPT_ISSUED_AT"
    --expires-at "$COMPANION_PUBLIC_KEY_RECEIPT_EXPIRES_AT"
    --handoff "$COMPANION_HANDOFF"
    --minimum-rollback-floor "$COMPANION_ROLLBACK_FLOOR")
  env -i PATH="$PATH" HOME="${HOME-}" TMPDIR="${TMPDIR:-/tmp}" \
    "$COMPANION_SIGNER" "${public_key_receipt_args[@]}" >/dev/null \
    || fail 'public key receipt production failed'
  [[ -d "$public_key_bundle_path" && ! -L "$public_key_bundle_path" ]] \
    || fail 'public key receipt production failed'
  bundle_entry_count=$(find "$public_key_bundle_path" -mindepth 1 -maxdepth 1 -print | wc -l)
  [[ "${bundle_entry_count//[[:space:]]/}" == '2' ]] \
    || fail 'public key receipt production failed'
  for entry in public-key-receipt.json public-key-receipt.sig; do
    [[ -f "$public_key_bundle_path/$entry" && ! -L "$public_key_bundle_path/$entry" ]] \
      || fail 'public key receipt production failed'
  done
  [[ "$(wc -c <"$public_key_bundle_path/public-key-receipt.sig" | tr -d '[:space:]')" == '64' ]] \
    || fail 'public key receipt production failed'
  env -i PATH="$PATH" HOME="${HOME-}" TMPDIR="${TMPDIR:-/tmp}" \
    "$COMPANION_RECEIPT_VERIFIER" \
    --receipt "$public_key_bundle_path/public-key-receipt.json" \
    --signature "$public_key_bundle_path/public-key-receipt.sig" \
    --signing-key "$COMPANION_SIGNING_KEY_FILE" \
    --key-id "$COMPANION_KEY_ID" \
    --issued-at "$COMPANION_PUBLIC_KEY_RECEIPT_ISSUED_AT" \
    --expires-at "$COMPANION_PUBLIC_KEY_RECEIPT_EXPIRES_AT" \
    --handoff "$COMPANION_HANDOFF" \
    --minimum-rollback-floor "$COMPANION_ROLLBACK_FLOOR" \
    || fail 'public key receipt independent verification failed'
  if [[ -n "${COMPANION_MANIFEST_VERIFIER-}" ]]; then
    env -i PATH="$PATH" HOME="${HOME-}" TMPDIR="${TMPDIR:-/tmp}" \
      "$COMPANION_MANIFEST_VERIFIER" \
      --artifact "$artifact_path" \
      --manifest "$manifest_path" \
      --signature "$signature_path" \
      --receipt "$public_key_bundle_path/public-key-receipt.json" \
      --receipt-signature "$public_key_bundle_path/public-key-receipt.sig" \
      --signing-key "$COMPANION_SIGNING_KEY_FILE" \
      --key-id "$COMPANION_KEY_ID" \
      --version "$COMPANION_VERSION" \
      --platform "$COMPANION_PLATFORM" \
      --architecture "$COMPANION_ARCHITECTURE" \
      --handoff "$COMPANION_HANDOFF" \
      --minimum-rollback-floor "$COMPANION_ROLLBACK_FLOOR" \
      || fail 'manifest and artifact independent verification failed'
  fi
  signing_key_digest_after=$(sha256_file "$COMPANION_SIGNING_KEY_FILE") \
    || fail 'manifest_public_key_digest_mismatch'
  [[ "$signing_key_digest_before" == "$signing_key_digest_after" ]] \
    || fail 'manifest_public_key_digest_mismatch'
  printf 'companion release: public key receipt phase %s produced\n' "$release_phase"
}
