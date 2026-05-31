// Package build declares the contract for turning Python source all the
// way into a native executable: transpile to the target language, then
// link that to a binary. It owns the protocols it needs from below — a way
// to generate target source and a way to link it — without knowing any
// concrete implementation. The orchestrator supplies those.
package build

import "pythoncompiler/domain"

// Build is the operation a caller invokes: take Python source (a single
// file or a discovered multi-module program) and an output path, and
// produce a native executable on disk.
type Build interface {
	Execute(src domain.Source, out string) (domain.Built, error)
	ExecuteProgram(prog domain.Program, out string) (domain.Built, error)
}

// GenerateFn is the transpile capability for a single source file: Python
// in, generated target-language source out. Satisfied by the compile use
// case.
type GenerateFn func(src domain.Source) (domain.Generated, error)

// GenerateProgramFn is the transpile capability for a multi-module program.
type GenerateProgramFn func(prog domain.Program) (domain.Generated, error)

// LinkFn is the toolchain capability: target-language source plus an output
// path in, a native executable on disk out, returning the compiler used.
// Satisfied by the ccompiler infra adapter.
type LinkFn func(source, outPath string) (compiler string, err error)
