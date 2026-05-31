package cli

import "pythoncompiler/domain"

// StateKind is the view model's state, exposed as an enum so the view
// decides how to present it. The view model never produces display text.
type StateKind int

const (
	StateIdle    StateKind = iota
	StateSuccess           // AST holds a JSON document
	StateError
	StateGenerated // Source holds target-language code
	StateBuilt     // Built holds the produced executable's details
)

// ErrorKind classifies a failure without committing to any wording.
type ErrorKind int

const (
	ErrNone ErrorKind = iota
	ErrRead
	ErrParse
	ErrCompile
	ErrBuild
)

// ViewModel holds the parsing logic and exposes state as data + enums.
type ViewModel struct {
	parse   ParsePythonUseCase
	compile CompileUseCase
	build   BuildUseCase

	State    StateKind
	AST      string
	Source   string // generated target-language source
	Target   string // target identifier (e.g. "c")
	OutPath  string // path of the produced executable (StateBuilt)
	Compiler string // toolchain that linked the executable (StateBuilt)
	Err      ErrorKind
	Detail   string // raw diagnostic (e.g. line:col message) — data, not copy
}

// NewViewModel injects the use cases the view model depends on.
func NewViewModel(parse ParsePythonUseCase, compile CompileUseCase, build BuildUseCase) *ViewModel {
	return &ViewModel{parse: parse, compile: compile, build: build}
}

// OnParse runs the parse and updates state. A nil-returning read failure
// is surfaced by the caller as ErrRead before reaching here.
func (vm *ViewModel) OnParse(src domain.Source) {
	ast, err := vm.parse.Execute(src)
	if err != nil {
		vm.State = StateError
		vm.Err = ErrParse
		vm.Detail = err.Error()
		return
	}
	vm.State = StateSuccess
	vm.AST = ast.JSON
}

// OnCompile generates target source and updates state.
func (vm *ViewModel) OnCompile(src domain.Source) {
	gen, err := vm.compile.Execute(src)
	if err != nil {
		vm.State = StateError
		vm.Err = ErrCompile
		vm.Detail = err.Error()
		return
	}
	vm.State = StateGenerated
	vm.Source = gen.Source
	vm.Target = gen.Target
}

// OnCompileProgram generates target source for a multi-module program
// (the entry file plus every local module it transitively imports) and
// updates state.
func (vm *ViewModel) OnCompileProgram(prog domain.Program) {
	gen, err := vm.compile.ExecuteProgram(prog)
	if err != nil {
		vm.State = StateError
		vm.Err = ErrCompile
		vm.Detail = err.Error()
		return
	}
	vm.State = StateGenerated
	vm.Source = gen.Source
	vm.Target = gen.Target
}

// OnBuild transpiles and links a single source into a native executable at
// out, then updates state.
func (vm *ViewModel) OnBuild(src domain.Source, out string) {
	built, err := vm.build.Execute(src, out)
	if err != nil {
		vm.State = StateError
		vm.Err = ErrBuild
		vm.Detail = err.Error()
		return
	}
	vm.setBuilt(built)
}

// OnBuildProgram transpiles and links a multi-module program (the entry file
// plus every local module it transitively imports) into a native executable
// at out, then updates state.
func (vm *ViewModel) OnBuildProgram(prog domain.Program, out string) {
	built, err := vm.build.ExecuteProgram(prog, out)
	if err != nil {
		vm.State = StateError
		vm.Err = ErrBuild
		vm.Detail = err.Error()
		return
	}
	vm.setBuilt(built)
}

func (vm *ViewModel) setBuilt(built domain.Built) {
	vm.State = StateBuilt
	vm.OutPath = built.OutPath
	vm.Compiler = built.Compiler
}

// OnReadError records that the source could not be loaded.
func (vm *ViewModel) OnReadError() {
	vm.State = StateError
	vm.Err = ErrRead
}
