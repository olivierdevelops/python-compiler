// Package features declares the system's capabilities as structs of
// capability functions. There are no implementations here — the
// orchestrator builds the struct values with the right closures plugged in.
package features

// Parser is the capability of turning Python source text into a JSON AST
// document. The orchestrator wires Parse to a concrete engine adapter.
type Parser struct {
	Parse func(code string) (jsonAST string, err error)
}
