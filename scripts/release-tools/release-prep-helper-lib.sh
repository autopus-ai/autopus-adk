#!/usr/bin/env bash
# Canary helper freshness for release-prep.sh, kept apart so it is testable
# without a staged OMP, a gateway or the signing keys.
#
# prepare-release.sh --apply refuses an installed helper that is not the one
# its source commit builds. Any change to the helper source or the release Go
# toolchain therefore needs install-canary-helper.sh again, and the operator
# used to find out only midway through --apply. release-prep.sh now checks
# before both --preflight and --apply and reinstalls when the helper is stale.
#
# Reinstalling still takes the operator's password: the helper runs as root
# without one, so letting it replace itself silently would let any commit on
# main become passwordless root code on the operator's machine. Without a
# terminal, install-canary-helper.sh asks through the macOS password dialog.

readonly release_prep_helper_path='/Library/PrivilegedHelperTools/co.autopus.release-canary'
readonly release_prep_helper_source_url='https://github.com/autopus-ai/autopus-adk.git'

# release_prep_helper_toolchain GO_MOD prints the toolchain go.mod pins; the
# release scripts pin the same one (release_toolchain_pin_agreement_test.go).
release_prep_helper_toolchain() {
  local toolchain
  toolchain=$(awk '/^toolchain go[0-9]+\.[0-9]+\.[0-9]+$/ { print $2; exit }' "$1" 2>/dev/null)
  [[ -n "$toolchain" ]] || { printf 'release prep: cannot read the Go toolchain from %s\n' "$1" >&2; return 1; }
  printf '%s\n' "$toolchain"
}

# release_prep_helper_sudo_probe INSTALLED prints the exit status of running
# the helper through passwordless sudo with no arguments: the helper exits 125,
# sudo exits 1 when it would need a password. The tests redefine this function
# so the result does not depend on the host's sudo policy.
release_prep_helper_sudo_probe() {
  local status=0
  /usr/bin/sudo -n "$1" >/dev/null 2>&1 || status=$?
  printf '%s\n' "$status"
}

# release_prep_helper_state BUILT INSTALLED prints current, stale or missing.
# A helper is current only when it is the built bytes and sudo runs it without
# a password.
release_prep_helper_state() {
  local built=$1 installed=$2
  [[ -f "$installed" && ! -L "$installed" ]] || { printf 'missing\n'; return 0; }
  if [[ "$(shasum -a 256 "$installed" | awk '{print $1}')" != "$(shasum -a 256 "$built" | awk '{print $1}')" ]]; then
    printf 'stale\n'
    return 0
  fi
  if [[ "$(release_prep_helper_sudo_probe "$installed")" == '125' ]]; then printf 'current\n'; else printf 'stale\n'; fi
}

# release_prep_ensure_helper REPO_ROOT MODE builds the helper the way
# prepare-release.sh does and reinstalls it when it is missing or stale.
# install-canary-helper.sh builds GitHub's main, so it reinstalls only when
# HEAD is main and the checkout is clean: the installer that runs, and whose
# root steps get the password, is this checkout's file. Otherwise, or with
# ADK_RELEASE_HELPER_AUTO_INSTALL=0, it only says what to do and leaves the
# refusal to --apply. --preflight never uses the helper, so a cancelled or
# failed reinstall only warns there. The RELEASE_PREP_HELPER_* variables exist
# for the tests; each only changes what this pre-check looks at, and --apply
# still verifies the real helper.
release_prep_ensure_helper() {
  local repo_root=$1 mode=${2:---apply} toolchain temp state head main installed status=0
  installed=${RELEASE_PREP_HELPER_PATH:-$release_prep_helper_path}
  toolchain=$(release_prep_helper_toolchain "$repo_root/go.mod") || return 1
  temp=$(mktemp -d "${TMPDIR:-/tmp}/release-prep-helper.XXXXXX") || return 1
  if ! (cd "$repo_root" && env GOENV=off GOTOOLCHAIN="$toolchain" \
    go build -trimpath -buildvcs=false -o "$temp/canaryhelper" ./scripts/companion-release/canaryhelper); then
    rm -rf -- "$temp"
    printf 'release prep: cannot build the canary helper\n' >&2
    return 1
  fi
  state=$(release_prep_helper_state "$temp/canaryhelper" "$installed")
  if [[ "$state" == 'current' ]]; then rm -rf -- "$temp"; return 0; fi
  head=$(git -C "$repo_root" rev-parse HEAD)
  main=$(git ls-remote "${RELEASE_PREP_HELPER_SOURCE_URL:-$release_prep_helper_source_url}" refs/heads/main 2>/dev/null |
    awk '$2 == "refs/heads/main" { print $1 }')
  if [[ "$head" != "$main" ]]; then
    printf 'release prep: the canary helper is %s, and install-canary-helper.sh builds main (%s), not HEAD (%s); --apply will refuse it until this commit is main\n' \
      "$state" "${main:-unknown}" "$head" >&2
    rm -rf -- "$temp"; return 0
  fi
  if [[ -n "$(git -C "$repo_root" status --porcelain)" ]]; then
    printf 'release prep: the canary helper is %s, and the checkout has uncommitted changes, so its installer is not the one on main; commit or discard them, or run scripts/release-tools/install-canary-helper.sh yourself\n' \
      "$state" >&2
    rm -rf -- "$temp"; return 0
  fi
  if [[ "${ADK_RELEASE_HELPER_AUTO_INSTALL:-1}" != '1' ]]; then
    printf 'release prep: the canary helper is %s; run scripts/release-tools/install-canary-helper.sh\n' "$state" >&2
    rm -rf -- "$temp"; return 0
  fi
  printf 'release prep: the canary helper is %s; reinstalling it (macOS asks for your password once)\n' "$state" >&2
  ADK_CANARY_HELPER_EXPECTED_COMMIT=$head \
    "${RELEASE_PREP_HELPER_INSTALLER:-$repo_root/scripts/release-tools/install-canary-helper.sh}" || status=$?
  if [[ "$status" -ne 0 ]]; then
    rm -rf -- "$temp"
    if [[ "$mode" == '--preflight' ]]; then
      printf 'release prep: warning: the canary helper was not reinstalled; --apply will need it\n' >&2
      return 0
    fi
    return 1
  fi
  # The installer builds in a clean environment and this check in the
  # operator's; exported build settings (GOFLAGS, CGO_ENABLED, ...) would make
  # every run reinstall and --apply still refuse, so say so now.
  state=$(release_prep_helper_state "$temp/canaryhelper" "$installed")
  rm -rf -- "$temp"
  [[ "$state" == 'current' ]] && return 0
  printf 'release prep: the reinstalled canary helper still differs from this build; unset exported Go build settings (GOFLAGS, CGO_ENABLED, GOARCH) and run again\n' >&2
  [[ "$mode" == '--preflight' ]] && return 0
  return 1
}
