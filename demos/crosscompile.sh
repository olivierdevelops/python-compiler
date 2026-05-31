#!/usr/bin/env bash
# Cross-compile a Python program to a native binary for any target, using the
# transpiler's C output plus `zig cc` as a hermetic cross-compiler.
#
#   demos/crosscompile.sh <file.py> [target-triple] [out-path]
#
# With no target, it builds a matrix of common platforms (host, Linux x86_64
# and ARM64, Windows x86_64) into demos/.cross/ and prints `file` on each — a
# quick proof that the emitted C is portable. `zig cc` carries its own libc
# (musl for Linux, mingw for Windows) so a single host toolchain targets them
# all; no system cross-toolchain or sysroot is required.
#
# Examples:
#   demos/crosscompile.sh demos/fib_fast_doubling/main.py
#   demos/crosscompile.sh demos/fib_fast_doubling/main.py aarch64-linux-musl fib.arm
set -u
cd "$(dirname "$0")/.." || exit 2

SRC=${1:-}
if [ -z "$SRC" ] || [ ! -f "$SRC" ]; then
    echo "usage: demos/crosscompile.sh <file.py> [target-triple] [out-path]" >&2
    exit 2
fi
TARGET=${2:-}
OUT=${3:-}

command -v zig >/dev/null 2>&1 || { echo "zig not found on PATH (install with: brew install zig)" >&2; exit 2; }
export ZIG_GLOBAL_CACHE_DIR="$PWD/.zig-cache" ZIG_LOCAL_CACHE_DIR="$PWD/.zig-cache"

BIN=$(mktemp -d)/py2
go build -o "$BIN" . || { echo "go build failed" >&2; exit 2; }

C=$(mktemp).c
"$BIN" compile "$SRC" > "$C" || { echo "transpile failed for $SRC" >&2; exit 1; }

build_one() {
    local triple="$1" out="$2"
    if zig cc -std=c11 -O2 ${triple:+-target "$triple"} "$C" -lm -o "$out" 2>/tmp/zig.err; then
        printf "  [ok]  %-22s -> %s\n        %s\n" "${triple:-host}" "$out" "$(file -b "$out")"
    else
        printf "  [FAIL] %-22s: %s\n" "${triple:-host}" "$(head -1 /tmp/zig.err)"
        return 1
    fi
}

# Single explicit target.
if [ -n "$TARGET" ]; then
    out=${OUT:-"${SRC%.py}.$TARGET"}
    build_one "$TARGET" "$out"
    exit $?
fi

# Default: a small portability matrix.
DEST="demos/.cross"
mkdir -p "$DEST"
base=$(basename "${SRC%.py}")
echo "cross-compiling $SRC to demos/.cross/ ..."
fail=0
build_one ""                    "$DEST/$base.host"      || fail=1
build_one "x86_64-linux-musl"   "$DEST/$base.linux-x64" || fail=1
build_one "aarch64-linux-musl"  "$DEST/$base.linux-arm64" || fail=1
build_one "x86_64-windows"      "$DEST/$base.win-x64.exe" || fail=1
exit $fail
