#!/usr/bin/env bash
# The menu's update, dev update, particular version and install, against a
# curl that fails, sends something else, or works. The claim: nothing is
# called a success unless the published script ran and said so itself.
set -uo pipefail

SRC="${1:?usage: test-menu-update.sh /path/to/w-ui.sh}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# The menu acts as soon as it is sourced, so its functions are taken by name.
for f in run_published install update update_dev legacy_version; do
  body="$(sed -n "/^$f() {\$/,/^}\$/p" "$SRC")"
  [[ -n "$body" ]] || { echo "no $f() in $SRC"; exit 1; }
  printf '%s\n' "$body"
done > "$WORK/lib.sh"

fail=0
# try <what curl does> <function and arguments>: what was printed, then rc=N.
try() {
  local curl_does="$1"
  shift
  (
    # shellcheck disable=SC2034
    REPO_RAW=https://example.invalid yellow="" plain=""
    LOGE() { echo "ERR $*"; }
    LOGI() { echo "OK $*"; }
    confirm() { true; }
    before_show_menu() { echo MENU; }
    start() { echo STARTED; }
    curl() {
      local out=""
      while (($#)); do [[ "$1" == -o ]] && out="$2"; shift; done
      case "$curl_does" in
        down) return 6 ;;
        cut) printf '#!/usr/bin/env bash\necho RAN\nif true; then\n' > "$out" ; return 18 ;;
        html) echo '<html>blocked</html>' > "$out" ;;
        half) printf '#!/usr/bin/env bash\necho RAN\nif true; then\n' > "$out" ;;
        works) printf '#!/usr/bin/env bash\necho "RAN tag=${WUI_UPDATE_TAG:-} arg=${1:-}"\n' > "$out" ;;
        breaks) printf '#!/usr/bin/env bash\necho RAN\nexit 3\n' > "$out" ;;
      esac
    }
    # shellcheck disable=SC1091
    source "$WORK/lib.sh"
    TMPDIR="$WORK/tmp"; export TMPDIR; mkdir -p "$TMPDIR"
    "$@" <<< "1.4.0"
    echo "rc=$?"
    [[ -z "$(ls -A "$TMPDIR")" ]] || echo LEFTOVER
  )
}
has() { if [[ "$2" == *"$3"* ]]; then echo "  ok   $1"; else echo "  FAIL $1: no '$3' in: $2"; fail=1; fi; }
hasnt() { if [[ "$2" != *"$3"* ]]; then echo "  ok   $1"; else echo "  FAIL $1: '$3' in: $2"; fail=1; fi; }

for bad in down cut html half; do
  for cmd in "update 0" "update_dev 0" "legacy_version 0" "install 0"; do
    # shellcheck disable=SC2086
    out="$(try "$bad" $cmd)"
    has "$cmd, download $bad: said" "$out" "ERR Could not download"
    hasnt "$cmd, download $bad: not run" "$out" "RAN"
    hasnt "$cmd, download $bad: not called done" "$out" "OK "
    hasnt "$cmd, download $bad: nothing left" "$out" LEFTOVER
    [[ "$cmd" == install* ]] || has "$cmd, download $bad: status" "$out" "rc=1"
  done
done
hasnt "install that failed starts nothing" "$(try down install 0)" STARTED

for cmd in "update 0" "update_dev 0"; do
  # shellcheck disable=SC2086
  out="$(try breaks $cmd)"
  has "$cmd that fails: said" "$out" "did not finish"
  hasnt "$cmd that fails: not called done" "$out" "OK "
  has "$cmd that fails: status" "$out" "rc=1"
done
has "a failure in the menu goes back to it" "$(try down update)" MENU

out="$(try works update 0)"
has "update: run, latest" "$out" "RAN tag= arg="
has "update: done" "$out" "OK Update is complete"
hasnt "update: nothing left" "$out" LEFTOVER
has "update-dev: the dev channel" "$(try works update_dev 0)" "RAN tag=dev-latest"
has "legacy: the version asked for" "$(try works legacy_version 0)" "arg=v1.4.0"
has "install: starts" "$(try works install 0)" STARTED

exit "$fail"
