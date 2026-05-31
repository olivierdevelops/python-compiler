package cli

import "pythoncompiler/domain"

// ParsePythonUseCase is the protocol the view model needs. The consumer
// owns the protocol; the orchestrator injects something that satisfies it.
type ParsePythonUseCase interface {
	Execute(src domain.Source) (domain.AST, error)
}

// CompileUseCase is the protocol the view model needs to generate target
// source from Python. Satisfied by the orchestrator's compile impl. A
// single source compiles via Execute; a discovered multi-module program
// (entry plus its local imports) compiles via ExecuteProgram.
type CompileUseCase interface {
	Execute(src domain.Source) (domain.Generated, error)
	ExecuteProgram(prog domain.Program) (domain.Generated, error)
}

// BuildUseCase is the protocol the view model needs to turn Python all the
// way into a native executable on disk. Satisfied by the orchestrator's
// build impl, which transpiles then links with a C toolchain.
type BuildUseCase interface {
	Execute(src domain.Source, out string) (domain.Built, error)
	ExecuteProgram(prog domain.Program, out string) (domain.Built, error)
}
