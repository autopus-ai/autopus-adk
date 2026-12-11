#!/usr/bin/env bash
set -euo pipefail
umask 077

# A helper source or toolchain change used to surface only midway through
# --apply as "the installed release canary helper differs from this source
# commit". release-prep.sh now checks first and runs install-canary-helper.sh
# when the helper is missing or stale and HEAD is main.

tests_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd -- "$tests_dir/../../.." && pwd)
lib="$repo/scripts/release-tools/release-prep-helper-lib.sh"
wrapper="$repo/scripts/release-tools/release-prep.sh"
installer="$repo/scripts/release-tools/install-canary-helper.sh"
fail() { printf 'release prep helper test: %s\n' "$1" >&2; exit 1; }
contains() { grep -Fq -- "$2" "$1" || fail "$1 missing $2"; }
temp=$(mktemp -d "${TMPDIR:-/tmp}/release-prep-helper-test.XXXXXX")
trap 'chmod -R u+w "$temp" 2>/dev/null || true; rm -rf -- "$temp"' EXIT
# shellcheck source=../../release-tools/release-prep-helper-lib.sh
source "$lib"
unset ADK_RELEASE_HELPER_AUTO_INSTALL

# The toolchain comes from go.mod, the pin every release script agrees with.
toolchain=$(release_prep_helper_toolchain "$repo/go.mod")
expected=$(awk -F"'" '/^readonly expected_go_toolchain=/ { print $2 }' "$repo/scripts/companion-release/prepare-release.sh")
[[ "$toolchain" == "$expected" ]] || fail "go.mod toolchain $toolchain differs from prepare-release.sh $expected"
printf 'module x\n\ngo 1.26.0\n' >"$temp/go.mod"
if release_prep_helper_toolchain "$temp/go.mod" >/dev/null 2>&1; then
  fail 'a go.mod without a toolchain line still produced a toolchain'
fi

# State: missing, stale bytes, and the right bytes without a passwordless rule.
(cd "$repo" && env GOENV=off GOTOOLCHAIN="$toolchain" \
  go build -trimpath -buildvcs=false -o "$temp/built" ./scripts/companion-release/canaryhelper)
[[ "$(release_prep_helper_state "$temp/built" "$temp/absent")" == 'missing' ]] || fail 'an absent helper is not missing'
printf 'other\n' >"$temp/other"
[[ "$(release_prep_helper_state "$temp/built" "$temp/other")" == 'stale' ]] || fail 'different bytes are not stale'
cp "$temp/built" "$temp/same"
[[ "$(release_prep_helper_state "$temp/built" "$temp/same")" == 'stale' ]] ||
  fail 'the right bytes that sudo cannot run without a password are not stale'

# ensure: a local main stands in for GitHub; the installer is a stub.
git clone --quiet --bare --shared "$repo" "$temp/src.git"
head=$(git -C "$repo" rev-parse HEAD)
git -C "$temp/src.git" update-ref refs/heads/main "$head"
cat >"$temp/installer" <<EOF
#!/usr/bin/env bash
printf 'ran\n' >>"$temp/installer.log"
exit "\${STUB_STATUS:-0}"
EOF
chmod 0700 "$temp/installer"
run_ensure() {
  RELEASE_PREP_HELPER_PATH="$temp/absent" RELEASE_PREP_HELPER_SOURCE_URL="$temp/src.git" \
    RELEASE_PREP_HELPER_INSTALLER="$temp/installer" release_prep_ensure_helper "$repo" 2>"$temp/err"
}
installer_runs() { [[ -f "$temp/installer.log" ]] && wc -l <"$temp/installer.log" | tr -d ' ' || printf '0\n'; }

run_ensure || fail 'ensure failed with a working installer'
[[ "$(installer_runs)" == 1 ]] || fail 'a missing helper on main did not run the installer'
contains "$temp/err" 'the canary helper is missing; reinstalling it'

ADK_RELEASE_HELPER_AUTO_INSTALL=0 run_ensure || fail 'ensure failed with auto install off'
[[ "$(installer_runs)" == 1 ]] || fail 'ADK_RELEASE_HELPER_AUTO_INSTALL=0 still ran the installer'
contains "$temp/err" 'run scripts/release-tools/install-canary-helper.sh'

if STUB_STATUS=1 run_ensure; then fail 'a failing installer did not fail ensure'; fi
[[ "$(installer_runs)" == 2 ]] || fail 'the failing installer did not run'

git -C "$temp/src.git" update-ref refs/heads/main "$(git -C "$repo" rev-parse HEAD~1)"
run_ensure || fail 'ensure failed off main'
[[ "$(installer_runs)" == 2 ]] || fail 'the installer ran although HEAD is not main'
contains "$temp/err" 'install-canary-helper.sh builds main'

# Wiring: the wrapper checks before handing over to prepare-release.sh, and
# the installer has a path that needs no terminal.
ensure_line=$(grep -n '^release_prep_ensure_helper "\$repo_root"' "$wrapper" | cut -d: -f1)
prep_line=$(grep -n '^scripts/companion-release/prepare-release.sh' "$wrapper" | cut -d: -f1)
[[ -n "$ensure_line" && -n "$prep_line" && "$ensure_line" -lt "$prep_line" ]] ||
  fail 'release-prep.sh does not check the helper before prepare-release.sh'
contains "$installer" 'if [[ -t 0 ]]; then'
contains "$installer" 'with administrator privileges'

printf 'release prep helper test: PASS\n'
