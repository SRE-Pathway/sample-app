#!/usr/bin/env bash
# release-tag-free.sh must say "free" only when the registry positively reports the tag missing.
set -u
S="$(dirname "$0")/../scripts/release-tag-free.sh"; rc=0
check() { "$S" "$2" >/dev/null 2>&1; got=$?; if [ "$got" == "$1" ]; then echo "PASS $3"; else echo "FAIL $3 (exit $got, want $1)"; rc=1; fi; }
check 1 ghcr.io/sre-pathway/sample-app:0.1.0      "published tag is not free"
check 0 ghcr.io/sre-pathway/sample-app:99.99.99   "unpublished tag is free"
check 2 registry.invalid/nope/app:1.0.0           "unreachable registry is an error, not 'free'"
exit $rc
