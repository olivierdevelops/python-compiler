package domain

// IRExpr is a typed expression node. The expression parser builds the
// tree with types unset; the type checker fills Type() in (and inserts
// Coerce nodes where an implicit numeric promotion is needed) so the
// backend can emit type-correct target code without re-deriving types.
type IRExpr interface {
	Type() IRType
}

// IntLit carries the integer literal's source text verbatim (so 0x10,
// 1_000, etc. survive should the subset grow).
type IntLit struct{ Text string }

// FloatLit carries the float literal's source text.
type FloatLit struct{ Text string }

type BoolLit struct{ Val bool }

// StrLit holds the decoded string contents (no surrounding quotes); the
// backend re-quotes/escapes for its target.
type StrLit struct{ Val string }

// Name is a variable reference, resolved to its declared type by the
// checker.
type Name struct {
	Ident string
	Ty    IRType
}

// Unary is `-x` or `not x`.
type Unary struct {
	Op string
	X  IRExpr
	Ty IRType
}

// Binary is any infix operation; Ty is the checked result type.
type Binary struct {
	Op   string
	L, R IRExpr
	Ty   IRType
}

// Call is a function call by name. Ty is the callee's return type.
//
// ArgNames is a transient, parser-only parallel slice to Args: a non-empty
// entry marks the matching arg as a keyword argument (`f(x=3)`). The checker
// consumes it in bindArgs — reordering keyword args and filling defaults into
// final positional order — and then clears it, so the backend always sees a
// plain positional Args list.
//
// Builtin, when non-empty, tags this call as one of the compiler's built-in
// functions ("abs", "min", "max", "int", "float"). The checker sets it (only
// when the name is not shadowed by a user function) so the backend emits the
// right C form instead of an ordinary call, without re-deciding by name.
type Call struct {
	Callee   string
	Args     []IRExpr
	ArgNames []string
	Builtin  string
	Ty       IRType
}

// Ternary is Python's conditional expression `Then if C else Else`. The
// checker requires C to be numeric/boolean and the two arms to share a type
// (numeric arms are balanced with the usual int->float promotion). The
// backend renders it as C's `(C ? Then : Else)`.
type Ternary struct {
	C, Then, Else IRExpr
	Ty            IRType
}

// Coerce is an implicit numeric promotion inserted by the checker (e.g.
// int -> float when an int feeds a float context). The backend renders it
// as a target cast.
type Coerce struct {
	X  IRExpr
	To IRType
}

func (IntLit) Type() IRType   { return TypeInt }
func (FloatLit) Type() IRType { return TypeFloat }
func (BoolLit) Type() IRType  { return TypeBool }
func (StrLit) Type() IRType   { return TypeStr }
func (e Name) Type() IRType   { return e.Ty }
func (e Unary) Type() IRType  { return e.Ty }
func (e Binary) Type() IRType { return e.Ty }
func (e Call) Type() IRType    { return e.Ty }
func (e Ternary) Type() IRType { return e.Ty }
func (e Coerce) Type() IRType  { return e.To }
