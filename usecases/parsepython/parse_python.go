// Package parsepython declares the operation of parsing a Python source
// unit into an AST. It owns the contract its consumer (the orchestrator)
// expects, and the shape of the feature capability it needs from below.
package parsepython

import "pythoncompiler/domain"

// ParsePython is the protocol the orchestrator satisfies when it builds
// the wired-up implementation.
type ParsePython interface {
	Execute(src domain.Source) (domain.AST, error)
}

// ParseFn is the shape of the feature capability this use case needs.
// The orchestrator passes features.Parser.Parse here.
type ParseFn func(code string) (jsonAST string, err error)
