#!/usr/bin/env bash
# Prove the compiled C produces the SAME output as real CPython for every
# runnable demo. For each demo:
#   1. run it in a real CPython virtualenv             -> reference output
#        - multi-file project: `python main.py` (real imports resolve)
#        - single file:        `python source.py`
#   2. transpile the same program to C, compile, run   -> actual output
#        - multi-file project: `compile main.py` follows the import graph
#          automatically, pulling every local module into ONE translation unit
#   3. compare, normalizing only print-formatting differences:
#        - bools:  Python True/False  vs  C 1/0
#        - floats: numeric, tol = max(1e-6, 1e-9*|value|)
#      everything else must match token-for-token.
#
# Exits non-zero on any DIFF.
set -u
cd "$(dirname "$0")/.." || exit 2

VENV="demos/.venv"
if [ ! -d "$VENV" ]; then
    echo "creating CPython virtualenv at $VENV ..."
    python3 -m venv "$VENV" || { echo "venv creation failed"; exit 2; }
fi
PY="$VENV/bin/python"

CC=${CC:-"zig cc"}
export ZIG_GLOBAL_CACHE_DIR="$PWD/.zig-cache" ZIG_LOCAL_CACHE_DIR="$PWD/.zig-cache"

BIN=$(mktemp -d)/py2
go build -o "$BIN" . || { echo "go build failed"; exit 2; }

compare() {
    "$PY" - "$1" "$2" <<'PYEOF'
import sys
def toks(s):
    out = []
    for t in s.split():
        if t == "True":  out.append("1")
        elif t == "False": out.append("0")
        else: out.append(t)
    return out
a, b = toks(sys.argv[1]), toks(sys.argv[2])
if len(a) != len(b):
    sys.exit(1)
for x, y in zip(a, b):
    if x == y:
        continue
    try:
        fx, fy = float(x), float(y)
    except ValueError:
        sys.exit(1)
    if abs(fx - fy) > max(1e-6, 1e-9 * abs(fx)):
        sys.exit(1)
sys.exit(0)
PYEOF
}

printf "%-22s %-22s %-22s %s\n" "demo" "cpython" "compiled-c" "verdict"
fail=0
count=0
for dir in demos/*/; do
    name=$(basename "$dir")
    case "$name" in parse_*|error_*) continue ;; esac

    if [ -f "$dir/main.py" ]; then
        ref=$("$PY" "$dir/main.py" 2>/dev/null)
        src="$dir/main.py"
    elif [ -f "$dir/source.py" ] && grep -q "def main" "$dir/source.py"; then
        ref=$("$PY" "$dir/source.py" 2>/dev/null)
        src="$dir/source.py"
    else
        continue
    fi

    "$BIN" compile "$src" > /tmp/v.c 2>/dev/null || { echo "$name: emit failed"; fail=1; continue; }
    $CC -std=c11 /tmp/v.c -lm -o /tmp/v_bin 2>/dev/null      || { echo "$name: $CC failed"; fail=1; continue; }
    act=$(/tmp/v_bin 2>/dev/null)

    refline=$(echo "$ref" | tr '\n' ' ')
    actline=$(echo "$act" | tr '\n' ' ')
    if compare "$ref" "$act"; then
        verdict="MATCH"
    else
        verdict="DIFF"; fail=1
    fi
    printf "%-22s %-22.22s %-22.22s %s\n" "$name" "$refline" "$actline" "$verdict"
    count=$((count + 1))
done

echo
if [ "$fail" -ne 0 ]; then
    echo "MISMATCH: at least one demo's compiled C differs from CPython"; exit 1
fi
echo "all $count runnable demos: CPython output == compiled-C output"
