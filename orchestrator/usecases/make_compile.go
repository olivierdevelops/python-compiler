package orchusecases

import (
	"encoding/json"
	"path/filepath"

	"pythoncompiler/domain"
	"pythoncompiler/usecases/compile"
)

// CompileImpl satisfies compile.Compile (and the io-side cli.CompileUseCase
// of the same shape). It chains the three capabilities it was given:
// parse Python → lower to typed IR → hand the IR to a backend.
type CompileImpl struct {
	parse   compile.ParseFn
	lower   compile.LowerFn
	backend compile.Backend
}

// MakeCompile wires the parser, lowering, and a chosen backend into the
// compile use case. Swapping the backend (C → Rust) is the only change
// needed to retarget.
func MakeCompile(parse compile.ParseFn, backend compile.Backend) *CompileImpl {
	return &CompileImpl{parse: parse, lower: lowerAST, backend: backend}
}

func (c *CompileImpl) Execute(src domain.Source) (domain.Generated, error) {
	jsonAST, err := c.parse(src.Code)
	if err != nil {
		return domain.Generated{}, err
	}
	mod, err := c.lower(jsonAST)
	if err != nil {
		return domain.Generated{}, err
	}
	source, err := c.backend.Emit(mod)
	if err != nil {
		return domain.Generated{}, err
	}
	return domain.Generated{Target: c.backend.Name(), Source: source}, nil
}

// ExecuteProgram compiles a discovered multi-module program. Each module is
// parsed independently into its top-level AST nodes; lowerProgram keeps every
// module in its own namespace (mangling top-level names to <id>__<name>) and
// links them by import order; the backend emits one translation unit with a
// run-once init function per module. The entry module's init is what the C
// entry point invokes — the static analogue of `python main.py`.
func (c *CompileImpl) ExecuteProgram(prog domain.Program) (domain.Generated, error) {
	mods := make([]parsedModule, 0, len(prog.Modules))
	pathToID := map[string]string{}
	for _, m := range prog.Modules {
		jsonAST, err := c.parse(m.Code)
		if err != nil {
			return domain.Generated{}, err
		}
		var doc struct {
			Body []json.RawMessage `json:"body"`
		}
		if err := json.Unmarshal([]byte(jsonAST), &doc); err != nil {
			return domain.Generated{}, err
		}
		mods = append(mods, parsedModule{
			id:   m.ID,
			dir:  filepath.Dir(m.Path),
			body: doc.Body,
		})
		pathToID[filepath.Clean(m.Path)] = m.ID
	}

	irprog, err := lowerProgram(mods, pathToID, prog.Entry)
	if err != nil {
		return domain.Generated{}, err
	}
	source, err := c.backend.EmitProgram(irprog)
	if err != nil {
		return domain.Generated{}, err
	}
	return domain.Generated{Target: c.backend.Name(), Source: source}, nil
}
