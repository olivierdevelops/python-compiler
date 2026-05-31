#!/usr/bin/env bash
# Regenerate and verify every demo's committed artifacts.
#
#   <name>/ with main.py     -> multi-file project. `compile main.py` follows
#                               the import graph automatically, pulling every
#                               local module into ONE translation unit, emitted
#                               to program.c, compiled with `zig cc -std=c11
#                               -Wall`, and run -> program.out.
#   <name>/ with source.py   -> single-file program; same compile+run.
#   parse_<name>/            -> parse only, capturing ast.json.
#   error_<name>/            -> must be REJECTED by compile.
#
# The C compiler is `zig cc` (override with $CC), a drop-in clang that also
# cross-compiles to any target — see crosscompile.sh. Its build cache is kept
# in the repo-local .zig-cache/ (gitignored) so runs don't touch the global one.
#
# Exits non-zero if any demo misbehaves.
set -u
cd "$(dirname "$0")/.." || exit 2

CC=${CC:-"zig cc"}
export ZIG_GLOBAL_CACHE_DIR="$PWD/.zig-cache" ZIG_LOCAL_CACHE_DIR="$PWD/.zig-cache"

BIN=$(mktemp -d)/py2
go build -o "$BIN" . || { echo "go build failed"; exit 2; }

compile_run() {
    local name="$1" src="$2" dir="$3"
    if ! "$BIN" compile "$src" > "$dir/program.c" 2>/tmp/emit.err; then
        echo "  [FAIL ] $name: compile failed: $(head -1 /tmp/emit.err)"; return 1
    fi
    if ! $CC -std=c11 -Wall "$dir/program.c" -lm -o /tmp/demo_bin 2>/tmp/cc.err; then
        echo "  [FAIL ] $name: $CC failed: $(head -1 /tmp/cc.err)"; return 1
    fi
    if grep -q "int main(void)" "$dir/program.c"; then
        if /tmp/demo_bin > "$dir/program.out" 2>/dev/null; then
            echo "  [c+run] $name -> program.c, program.out  ($(tr '\n' ' ' < "$dir/program.out"))"
        else
            echo "  [FAIL ] $name: compiled binary crashed"; return 1
        fi
    else
        rm -f "$dir/program.out"
        echo "  [c]     $name -> program.c (no main; compile-only)"
    fi
    return 0
}

fail=0
for dir in demos/*/; do
    name=$(basename "$dir")
    case "$name" in
        parse_*)
            src="$dir/source.py"
            [ -f "$src" ] || continue
            if "$BIN" parse "$src" > "$dir/ast.json" 2>/dev/null; then
                echo "  [parse] $name -> ast.json"
            else
                echo "  [FAIL ] $name: expected a parseable AST"; fail=1
            fi
            ;;
        error_*)
            src="$dir/source.py"
            [ -f "$src" ] || continue
            if "$BIN" compile "$src" >/dev/null 2>&1; then
                echo "  [FAIL ] $name: expected rejection, but it compiled"; fail=1
            else
                echo "  [error] $name -> rejected (as expected)"
            fi
            ;;
        *)
            if [ -f "$dir/main.py" ]; then
                compile_run "$name" "$dir/main.py" "$dir" || fail=1
            elif [ -f "$dir/source.py" ]; then
                compile_run "$name" "$dir/source.py" "$dir" || fail=1
            fi
            ;;
    esac
done

if [ "$fail" -ne 0 ]; then
    echo "BUILD FAILED"; exit 1
fi
echo "all demos OK"
