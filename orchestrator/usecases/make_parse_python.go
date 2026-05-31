// Package orchusecases builds wired-up use case implementations from
// feature capabilities.
package orchusecases

import (
	"pythoncompiler/domain"
	"pythoncompiler/usecases/parsepython"
)

// ParsePythonImpl satisfies both the use case protocol
// (parsepython.ParsePython) and the io-side protocol (cli.ParsePythonUseCase),
// which happen to share a shape.
type ParsePythonImpl struct {
	parse parsepython.ParseFn
}

// MakeParsePython wires the feature capability into the use case impl.
func MakeParsePython(parse parsepython.ParseFn) *ParsePythonImpl {
	return &ParsePythonImpl{parse: parse}
}

// Execute parses the source and wraps the JSON output as an AST entity.
func (p *ParsePythonImpl) Execute(src domain.Source) (domain.AST, error) {
	out, err := p.parse(src.Code)
	if err != nil {
		return domain.AST{}, err
	}
	return domain.AST{JSON: out}, nil
}
