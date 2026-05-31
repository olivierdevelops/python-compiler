// Package ccompiler is a raw adapter to a host C toolchain. It writes C
// source to a temporary file and invokes a compiler to produce a native
// executable — it has no knowledge of the system's types or protocols.
package ccompiler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Compile writes cSource to a temporary .c file and compiles it into a
// native executable at outPath, returning the human-readable name of the
// toolchain it used. It prefers `zig cc` — a drop-in clang that ships its
// own libc and cross-compiles anywhere — and falls back to a plain `cc`.
// On failure the compiler's own diagnostics are included in the error.
func Compile(cSource, outPath string) (compiler string, err error) {
	dir, err := os.MkdirTemp("", "py2build")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)

	cFile := filepath.Join(dir, "program.c")
	if err := os.WriteFile(cFile, []byte(cSource), 0o644); err != nil {
		return "", err
	}

	name, args := toolchain(cFile, outPath)
	if name == "" {
		return "", fmt.Errorf("no C compiler found on PATH (install zig: brew install zig, or any cc)")
	}

	cmd := exec.Command(args[0], args[1:]...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s failed: %v\n%s", name, err, out)
	}
	return name, nil
}

// toolchain picks the compiler invocation, preferring zig cc over cc. It
// returns a display name plus the full argv; an empty name means neither
// compiler is available.
func toolchain(cFile, outPath string) (name string, argv []string) {
	flags := []string{"-std=c11", "-O2", cFile, "-lm", "-o", outPath}
	if zig, err := exec.LookPath("zig"); err == nil {
		return "zig cc", append([]string{zig, "cc"}, flags...)
	}
	if cc, err := exec.LookPath("cc"); err == nil {
		return "cc", append([]string{cc}, flags...)
	}
	return "", nil
}
