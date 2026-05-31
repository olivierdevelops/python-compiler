package domain

// IR is the language-agnostic, typed intermediate representation produced
// from a parsed Python AST. It is the contract every code-generation
// backend consumes: a backend receives an IRModule and renders it to a
// concrete target language. Because the IR is fully resolved (every value
// carries a type, every local is a declaration or a reassignment), adding
// a new target language means implementing one Emit over these types —
// nothing upstream changes.

// IRType is a scalar type name in the typed subset.
type IRType string

const (
	TypeInt   IRType = "int"
	TypeFloat IRType = "float"
	TypeBool  IRType = "bool"
	TypeStr   IRType = "str"
	TypeVoid  IRType = "void"
)

// IRModule is a whole translation unit: top-level typed globals and the
// set of top-level functions.
type IRModule struct {
	Globals []IRGlobal
	Funcs   []IRFunc
}

// IRProgram is a multi-module program lowered into one translation unit.
// Each module keeps its own namespace (names are mangled to <id>__<name>),
// and each carries an ordered Init body — its top-level statements run in
// source order inside a generated init function. This is what reproduces
// Python's import-time execution model statically: a module is "registered"
// (its inited flag set) before its body runs, so a circular import observes
// a partially-initialized module exactly as CPython does. Entry names the
// module whose init the C entry point invokes (== running `python main.py`).
type IRProgram struct {
	Modules []IRModuleUnit
	Entry   string
}

// IRModuleUnit is one source module within an IRProgram. Globals are
// declared at file scope (their initializers run as assignments inside
// Init); Funcs carry already-mangled names; Init is the module body — the
// statements that execute when the module is first imported, in order,
// including StmtInitModule edges to the modules it imports.
type IRModuleUnit struct {
	ID      string
	Globals []IRGlobal // declarations only; Init field of each is unused here
	Funcs   []IRFunc
	Init    []IRStmt
}

// IRGlobal is a module-level typed variable. Its initializer should be a
// constant expression (the C backend emits it as a static initializer).
type IRGlobal struct {
	Name string
	Type IRType
	Init IRExpr
}

// IRParam is one typed function parameter.
type IRParam struct {
	Name string
	Type IRType
}

// IRFunc is a top-level function definition with a fully typed signature.
type IRFunc struct {
	Name   string
	Params []IRParam
	Ret    IRType
	Body   []IRStmt
}

// StmtKind tags the variant of an IRStmt.
type StmtKind string

const (
	StmtReturn    StmtKind = "return"    // Expr (may be "")
	StmtDeclare   StmtKind = "declare"   // Name, Type, Expr — typed local decl
	StmtAssign    StmtKind = "assign"    // Name, Expr — reassign existing local
	StmtAugAssign StmtKind = "augassign" // Name, Op, Expr
	StmtExpr      StmtKind = "expr"      // Expr — bare expression (e.g. a call)
	StmtIf        StmtKind = "if"        // Cond, Body, Orelse
	StmtWhile     StmtKind = "while"     // Cond, Body
	StmtForRange  StmtKind = "forrange"  // Name, Start, Stop, Step, Body
	StmtBreak     StmtKind = "break"     //
	StmtContinue  StmtKind = "continue"  //
	StmtPass      StmtKind = "pass"      //
	// StmtInitModule lowers an `import`/`from … import` to a call that
	// ensures the named module is initialized. Name holds the target
	// module's ID. The backend emits `<Name>__init();`, guarded by that
	// module's run-once flag, so it is the static analogue of Python
	// inserting the module into sys.modules and executing its body.
	StmtInitModule StmtKind = "initmodule" // Name = target module ID
)

// IRStmt is a tagged union of statement variants. Only the fields named in
// the StmtKind comment above are meaningful for a given Kind. Expressions
// are typed IRExpr trees produced by the parser+checker.
type IRStmt struct {
	Kind StmtKind

	Expr IRExpr // return/expr/declare/assign value
	Name string // declare/assign target, or loop variable
	Type IRType // declare type
	Op   string // augassign operator (+=, -=, *=, /=)

	Cond   IRExpr // if/while condition
	Body   []IRStmt
	Orelse []IRStmt // if: else-arm (an elif lowers to a single nested If here)

	Start IRExpr // forrange bounds
	Stop  IRExpr
	Step  IRExpr
}
