#!/usr/bin/env bash
# Usage: release-tag-free.sh <image:tag>
# exit 0: the registry says the tag doesn't exist (safe to publish)
# exit 1: the tag already exists (release tags are immutable)
# exit 2: anything else (network, auth, rate limit): fail closed, never treat an error as "free"
set -uo pipefail
ref="${1:?usage: $0 <image:tag>}"
out="$(docker manifest inspect "$ref" 2>&1)"; rc=$?
if [ $rc -eq 0 ]; then echo "$ref exists"; exit 1; fi
if grep -qiE 'manifest unknown|no such manifest' <<<"$out"; then echo "$ref is free"; exit 0; fi
echo "cannot tell whether $ref exists: $out" >&2; exit 2
