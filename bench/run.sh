#!/usr/bin/env bash
# Run the PHP taint mechanism probes.
#
# webshell-detect is always used; Semgrep is used as a reference when it is
# available on PATH. See RESULTS.md for the current numbers and caveats.
set -uo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
cd "$HERE"
BIN=${BIN:-$ROOT/output/webshell-detect}
CONFIG=${CONFIG:-$ROOT/config}
if [[ ! -x "$BIN" ]]; then
  echo "error: $BIN not found; run 'make build' first" >&2
  exit 2
fi

echo "== webshell-detect =="
for f in php-taint/*.php; do
  out=$("$BIN" -quiet -config "$CONFIG" "$f" 2>&1)
  rc=$?
  tags=$(printf '%s\n' "$out" | sed -n 's/^Tags: //p')
  printf '%-28s exit=%d tags=%s\n' "$(basename "$f")" "$rc" "${tags:-none}"
done

if command -v semgrep >/dev/null 2>&1; then
  echo
  echo "== semgrep (php-taint.yaml) =="
  tmp=$(mktemp)
  trap 'rm -f "$tmp"' EXIT
  if semgrep scan --config php-taint.yaml --metrics off --json php-taint/ >"$tmp" 2>/dev/null; then
    python3 - "$tmp" <<'PY'
import json
import sys

data = json.load(open(sys.argv[1]))
hits = {}
for result in data["results"]:
    hits.setdefault(result["path"].split("/")[-1], []).append(result["start"]["line"])
for name in sorted(hits):
    print(f"{name:28s} lines={sorted(hits[name])}")
print(f"{len(hits)} file(s) with findings")
PY
  else
    echo "semgrep failed" >&2
  fi
fi