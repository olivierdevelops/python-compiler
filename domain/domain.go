// Package domain holds the entities that describe what the system is:
// a unit of Python source and the parsed AST produced from it.
package domain

// Source is a unit of Python source code to be parsed.
type Source struct {
	Path string
	Code string
}

// ModuleSource is one source file within a multi-module Program, tagged
// with a stable, C-safe ID derived from its path (the "import id" the
// linker uses to find a module inside the single emitted binary).
type ModuleSource struct {
	ID   string
	Path string
	Code string
}

// Program is the entry file plus every local module it transitively
// imports, discovered in dependency order. Entry is the ID of the module
// whose top-level code drives execution (the one run as `python main.py`).
type Program struct {
	Entry   string
	Modules []ModuleSource
}

// AST is the parsed result, serialized as a JSON document.
type AST struct {
	JSON string
}

// Generated is target-language source produced by a code-generation
// backend, tagged with the target it was emitted for.
type Generated struct {
	Target string
	Source string
}

// Built describes a native executable produced from a Python program:
// where it was written and which C toolchain linked it.
type Built struct {
	OutPath  string
	Compiler string
}
