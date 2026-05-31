// Package capyengine is a thin adapter over the Capy transpiler engine.
// It compiles the embedded python.capy grammar once and transpiles Python
// source into a JSON AST. It knows nothing about the rest of the system.
package capyengine

import (
	_ "embed"

	"github.com/luowensheng/capy"
)

//go:embed python.capy
var grammar string

// Engine wraps a compiled Capy library. Compile once, reuse across calls.
type Engine struct {
	lib *capy.Library
}

// New compiles the embedded Python grammar.
func New() (*Engine, error) {
	lib, err := capy.NewLibrary(grammar)
	if err != nil {
		return nil, err
	}
	return &Engine{lib: lib}, nil
}

// Transpile runs Python source through the grammar, returning a JSON AST.
func (e *Engine) Transpile(code string) (string, error) {
	return e.lib.Run(code)
}
