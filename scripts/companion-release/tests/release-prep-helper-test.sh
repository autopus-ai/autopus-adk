#!/usr/bin/env bash
set -euo pipefail
umask 077

# A helper source or toolchain change used to surface only midway through
# --apply as "the installed release canary helper differs from this source
# commit". release-prep.sh now checks first and runs install-canary-helper.sh
# when the helper is missing or stale, HEAD is main and the checkout is clean.
# Nothing here runs sudo or the real installer: the sudo probe is redefined so
# the result does not depend on the host's sudo policy (CI runners have
# passwordless sudo), and the installer is a stub.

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
unset ADK_RELEASE_HELPER_AUTO_INSTALL ADK_CANARY_HELPER_EXPECTED_COMMIT
probe_status=1
release_prep_helper_sudo_probe() { printf '%s\n' "$probe_status"; }

# The toolchain comes from go.mod, the pin every release script agrees with.
toolchain=$(release_prep_helper_toolchain "$repo/go.mod")
expected=$(awk -F"'" '/^readonly expected_go_toolchain=/ { print $2 }' "$repo/scripts/companion-release/prepare-release.sh")
[[ "$toolchain" == "$expected" ]] || fail "go.mod toolchain $toolchain differs from prepare-release.sh $expected"
printf 'module x\n\ngo 1.26.0\n' >"$temp/go.mod"
if release_prep_helper_toolchain "$temp/go.mod" >/dev/null 2>&1; then
  fail 'a go.mod without a toolchain line still produced a toolchain'
fi

# A clean checkout of HEAD, and a local main standing in for GitHub.
head=$(git -C "$repo" rev-parse HEAD)
git clone --quiet --shared --no-checkout "$repo" "$temp/work"
git -C "$temp/work" checkout --quiet "$head"
git clone --quiet --bare --shared "$repo" "$temp/src.git"
git -C "$temp/src.git" update-ref refs/heads/main "$head"
# ls-remote matches a pattern by its tail, so a decoy branch ending in
# refs/heads/main must not be read as main.
git -C "$temp/src.git" update-ref refs/heads/x/refs/heads/main "$(git -C "$repo" rev-parse HEAD~1)"
(cd "$temp/work" && env GOENV=off GOTOOLCHAIN="$toolchain" \
  go build -trimpath -buildvcs=false -o "$temp/built" ./scripts/companion-release/canaryhelper)

# State: missing, stale bytes, the right bytes without and with a passwordless rule.
[[ "$(release_prep_helper_state "$temp/built" "$temp/absent")" == 'missing' ]] || fail 'an absent helper is not missing'
printf 'other\n' >"$temp/other"
[[ "$(release_prep_helper_state "$temp/built" "$temp/other")" == 'stale' ]] || fail 'different bytes are not stale'
cp "$temp/built" "$temp/same"
[[ "$(release_prep_helper_state "$temp/built" "$temp/same")" == 'stale' ]] ||
  fail 'the right bytes that sudo cannot run without a password are not stale'
probe_status=125
[[ "$(release_prep_helper_state "$temp/built" "$temp/same")" == 'current' ]] ||
  fail 'the right bytes that sudo runs without a password are not current'

# The stub records each run and the commit it was told to expect; with
# STUB_INSTALL it puts the built helper in place the way the real one would.
cat >"$temp/installer" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\${ADK_CANARY_HELPER_EXPECTED_COMMIT:-}" >>"$temp/installer.log"
if [[ -n "\${STUB_INSTALL:-}" ]]; then cp "$temp/built" "\$STUB_INSTALL"; fi
exit "\${STUB_STATUS:-0}"
EOF
chmod 0700 "$temp/installer"
target="$temp/absent"
run_ensure() {
  RELEASE_PREP_HELPER_PATH="$target" RELEASE_PREP_HELPER_SOURCE_URL="$temp/src.git" \
    RELEASE_PREP_HELPER_INSTALLER="$temp/installer" release_prep_ensure_helper "$temp/work" "${mode:---apply}" 2>"$temp/err"
}
installer_runs() { [[ -f "$temp/installer.log" ]] && wc -l <"$temp/installer.log" | tr -d ' ' || printf '0\n'; }

# Current: nothing to do and nothing said.
target="$temp/same"
run_ensure || fail 'ensure failed for a current helper'
[[ "$(installer_runs)" == 0 && ! -s "$temp/err" ]] || fail 'a current helper was reinstalled or reported'

# Missing on a clean main: the installer runs, told which commit to build,
# and its result is checked again.
target="$temp/installed"
STUB_INSTALL="$temp/installed" run_ensure || fail 'ensure failed after a successful reinstall'
[[ "$(installer_runs)" == 1 ]] || fail 'a missing helper on main did not run the installer'
[[ "$(tail -1 "$temp/installer.log")" == "$head" ]] || fail 'the installer was not told the expected commit'
contains "$temp/err" 'the canary helper is missing; reinstalling it'
rm -f "$temp/installed"

# An installer that succeeds but leaves the helper stale fails --apply and
# only warns in --preflight.
if run_ensure; then fail 'a reinstall that left the helper missing passed --apply'; fi
contains "$temp/err" 'still differs from this build'
mode=--preflight run_ensure || fail 'a reinstall that left the helper missing failed --preflight'
[[ "$(installer_runs)" == 3 ]] || fail 'the stale-after-install cases did not run the installer'

# A failing (or cancelled) installer fails --apply and only warns in --preflight.
if STUB_STATUS=1 run_ensure; then fail 'a failing installer did not fail --apply'; fi
STUB_STATUS=1 mode=--preflight run_ensure || fail 'a failing installer failed --preflight'
contains "$temp/err" 'was not reinstalled; --apply will need it'
[[ "$(installer_runs)" == 5 ]] || fail 'the failing installer did not run'

# Reasons not to run the installer: auto install off, uncommitted changes, HEAD not main.
ADK_RELEASE_HELPER_AUTO_INSTALL=0 run_ensure || fail 'ensure failed with auto install off'
contains "$temp/err" 'run scripts/release-tools/install-canary-helper.sh'
printf 'x\n' >"$temp/work/uncommitted"
run_ensure || fail 'ensure failed in a dirty checkout'
contains "$temp/err" 'the checkout has uncommitted changes'
rm -f "$temp/work/uncommitted"
git -C "$temp/src.git" update-ref refs/heads/main "$(git -C "$repo" rev-parse HEAD~1)"
git -C "$temp/src.git" update-ref refs/heads/x/refs/heads/main "$head"
run_ensure || fail 'ensure failed off main'
contains "$temp/err" 'install-canary-helper.sh builds main'
[[ "$(installer_runs)" == 5 ]] || fail 'the installer ran although it should not have'

# The root steps of the no-terminal path, run as this user: root-only parts are
# replaced (owner flags, the sudoers directory, visudo by a stand-in that
# rejects a rule containing "!!"), the logic is not.
steps=$(awk '/^  root_steps=.set -eu$/ { on = 1; print "set -eu"; next }
  on { line = $0; if (sub(/.$/, "", line) && $0 ~ /exit 5.$/) { print line; exit } print }' "$installer")
[[ "$steps" == *'exit 5' && "$steps" == *'/.autopus-release-canary.'* ]] || fail 'cannot read the root steps from the installer'
printf '#!/bin/sh\n[ "$1" = -cqf ] && ! grep -q "!!" "$2"\n' >"$temp/visudo" && chmod 0700 "$temp/visudo"
mkdir "$temp/sudoers.d"
# sed, not ${var//}: bash 3.2 does not substitute a pattern that starts with /.
steps=$(printf '%s\n' "$steps" | sed -e 's|-o root -g wheel ||' -e "s|/usr/sbin/visudo -cqf|$temp/visudo -cqf|" \
  -e 's#/usr/sbin/visudo -cq || exit 5#true#' -e "s|/etc/sudoers.d|$temp/sudoers.d|")
[[ "$steps" != *'/etc/sudoers.d'* && "$steps" != *'-o root'* && "$steps" == *"$temp/visudo -cqf"* ]] ||
  fail 'the root steps were not rewritten for a non-root run'
printf 'helper\n' >"$temp/src-bin"
sha=$(shasum -a 256 "$temp/src-bin" | awk '{print $1}')
root_run() { sh -c "$steps" sh "$temp/src-bin" "$1" "$2" "$temp/sudoers.d/rule" "$3" && echo 0 || echo $?; }
[[ "$(root_run "$temp/dest" "$sha" user.name)" == 0 ]] || fail 'the root steps failed on good input'
[[ "$(cat "$temp/sudoers.d/rule")" == "user.name ALL=(root) NOPASSWD: $temp/dest" ]] || fail 'the root steps wrote a different rule'
[[ "$(root_run "$temp/dest2" deadbeef user.name)" == 3 && ! -e "$temp/dest2" ]] || fail 'a digest mismatch did not exit 3 and remove the helper'
rm -f "$temp/sudoers.d/rule"
[[ "$(root_run "$temp/dest3" "$sha" 'bad!!')" == 4 && ! -e "$temp/sudoers.d/rule" ]] || fail 'a rejected rule did not exit 4 or was moved in'
[[ -z "$(ls -A "$temp/sudoers.d")" ]] || fail 'the root steps left a staged rule behind'
contains "$installer" 'quoted form of (item 1 of argv)'
contains "$installer" 'quoted form of (item i of argv)'

# Wiring: the wrapper checks before handing over to prepare-release.sh, and
# the installer takes the no-terminal path only without a terminal.
ensure_line=$(grep -n '^release_prep_ensure_helper "\$repo_root" "\$mode"' "$wrapper" | cut -d: -f1)
prep_line=$(grep -n '^scripts/companion-release/prepare-release.sh' "$wrapper" | cut -d: -f1)
[[ -n "$ensure_line" && -n "$prep_line" && "$ensure_line" -lt "$prep_line" ]] ||
  fail 'release-prep.sh does not check the helper before prepare-release.sh'
contains "$installer" 'if [[ -t 0 ]]; then'
contains "$installer" 'with administrator privileges'

printf 'release prep helper test: PASS\n'
