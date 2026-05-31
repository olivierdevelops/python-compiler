// Package compile declares the contract for turning Python source into a
// target language. It owns the protocols it needs from the layers below —
// a parser, an IR lowering step, and a code-generation backend — without
// knowing any concrete implementation. The orchestrator supplies those.
package compile

import "pythoncompiler/domain"

// Compile is the operation a caller invokes: take a unit of Python source
// and return generated target-language source.
type Compile interface {
	Execute(src domain.Source) (domain.Generated, error)
	// ExecuteProgram compiles a multi-module program (the entry file plus
	// every local module it transitively imports) into one target-language
	// translation unit, preserving each module's namespace and import order.
	ExecuteProgram(prog domain.Program) (domain.Generated, error)
}

// ParseFn is the parser capability this use case needs: Python text in,
// JSON AST out. Satisfied by the Capy engine adapter.
type ParseFn func(code string) (jsonAST string, err error)

// LowerFn is the lowering capability: a JSON AST document in, a fully
// typed, language-agnostic IR module out.
type LowerFn func(jsonAST string) (domain.IRModule, error)

// Backend is the code-generation contract — the seam the user asked for.
// A new target language is added by implementing this single method over
// the shared IR; nothing upstream of the backend changes. C is the first
// implementation; Rust (or any other) plugs in the same way.
type Backend interface {
	// Name is the target identifier (e.g. "c"), used for tagging output.
	Name() string
	// Emit renders a typed IR module to concrete target-language source.
	Emit(mod domain.IRModule) (source string, err error)
	// EmitProgram renders a multi-module IR program (each module kept in its
	// own namespace, linked by init-order edges) to one translation unit.
	EmitProgram(prog domain.IRProgram) (source string, err error)
}
