#!/usr/bin/env bash
# Exercise the checkers with controlled Git and coverage output.
set -euo pipefail

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/.git"
unset FAIL TEXT GO_STATUS
cat > "$tmp/git" <<'GIT'
#!/usr/bin/env sh
set -eu
case "$2" in
    ls-files) printf 'source file.go\n' ;;
    check-attr)
        [ "$(cat)" = 'source file.go' ]
        printf 'source file.go: text: %s\n' "${TEXT:-unset}" ;;
    *) exit 2 ;;
esac
# A command can fail after writing partial output.
if [ "$2" = "${FAIL:-}" ]; then exit 128; fi
GIT

cat > "$tmp/go" <<'GO'
#!/usr/bin/env sh
set -eu
[ "$1" = tool ] && [ "$2" = cover ] && [ "$3" = -func=profile ] || exit 2
printf '%s\n' "$REPORT"
exit "${GO_STATUS:-0}"
GO
chmod +x "$tmp/git" "$tmp/go"
export PATH="$tmp:$PATH"

expect_failure() {
    if "$@" > "$tmp/output" 2>&1; then
        echo "Expected failure: $*" >&2
        cat "$tmp/output" >&2
        exit 1
    fi
}

attrs=(scripts/gitattributes-check.sh --git-dir "$tmp" --disable-color)
"${attrs[@]}"
FAIL=ls-files expect_failure "${attrs[@]}"
FAIL=check-attr expect_failure "${attrs[@]}"
TEXT=auto expect_failure "${attrs[@]}"
grep -Fq 'source file.go' "$tmp/output"

coverage=(scripts/check-coverage.sh profile 90)
REPORT='total: (statements) 90.0%' "${coverage[@]}"
REPORT='total: (statements) 100%' "${coverage[@]}"
REPORT='total: (statements) 89.9%' expect_failure "${coverage[@]}"
REPORT='pkg/file.go:1: main 100%' expect_failure "${coverage[@]}"
REPORT='total: (statements) 100% junk' expect_failure "${coverage[@]}"
REPORT='total: broken 100%' expect_failure "${coverage[@]}"
REPORT='total: (statements) n/a' expect_failure "${coverage[@]}"
REPORT='total: (statements) 100' expect_failure "${coverage[@]}"
REPORT='total: (statements) 101%' expect_failure "${coverage[@]}"
REPORT=$'total: (statements) 95%\ntotal: (statements) 90%' expect_failure "${coverage[@]}"
REPORT='total: (statements) 95%' expect_failure scripts/check-coverage.sh profile invalid
REPORT='total: (statements) 95%' GO_STATUS=2 expect_failure "${coverage[@]}"
