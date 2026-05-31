package orchusecases

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"pythoncompiler/domain"
)

// This file implements the multi-module compile path. Where lower.go flattens
// a single file, lowerProgram keeps every module as its own namespace and
// links them into one IRProgram: each module's top-level names are mangled to
// <id>__<name>, its imports become init-order edges, and its body becomes an
// ordered init sequence. The C backend then emits one run-once init function
// per module, so the program reproduces Python's import semantics — including
// circular imports observing a partially-initialized module — entirely at
// build time, with no runtime.

// modExports is what one module makes visible to importers: its top-level
// function signatures and the declared types of its module-level globals.
// Names are the module's own (unmangled) identifiers.
type modExports struct {
	globals map[string]domain.IRType
	funcs   map[string]funcSig
}

// nsKind tags what a name in a module's namespace refers to.
type nsKind int

const (
	nsGlobal nsKind = iota // a value (own global, or `from m import x` value)
	nsFunc                 // a function (own def, or imported function)
	nsModule               // a module alias (`import m`, `from . import m`)
)

// nsEntry is one binding in a module's namespace.
type nsEntry struct {
	kind    nsKind
	mangled string        // C identifier for nsGlobal/nsFunc
	ty      domain.IRType // value type for nsGlobal
	sig     funcSig       // signature for nsFunc
	modID   string        // target module ID for nsModule
}

// resolver resolves names within one module to mangled C identifiers,
// consulting the program-wide export table for module-qualified access.
type resolver struct {
	self    string
	exports map[string]modExports
	ns      map[string]nsEntry
}

// resolveName resolves a (possibly module-qualified) value reference,
// returning its type and the mangled C name to emit. Locals shadow the
// module namespace and are emitted verbatim (they are plain C locals).
func (r *resolver) resolveName(ident string, locals map[string]domain.IRType) (domain.IRType, string, error) {
	if !strings.Contains(ident, ".") {
		if t, ok := locals[ident]; ok {
			return t, ident, nil
		}
		e, ok := r.ns[ident]
		if !ok {
			return "", "", fmt.Errorf("undefined name %q", ident)
		}
		switch e.kind {
		case nsGlobal:
			return e.ty, e.mangled, nil
		case nsFunc:
			return "", "", fmt.Errorf("function %q cannot be used as a value (no function values in the subset)", ident)
		default:
			return "", "", fmt.Errorf("module %q cannot be used as a value", ident)
		}
	}
	mod, attr, _ := strings.Cut(ident, ".")
	if _, ok := locals[mod]; ok {
		return "", "", fmt.Errorf("%q is a local value, not a module", mod)
	}
	e, ok := r.ns[mod]
	if !ok || e.kind != nsModule {
		return "", "", fmt.Errorf("undefined module %q in %q", mod, ident)
	}
	if strings.Contains(attr, ".") {
		return "", "", fmt.Errorf("nested attribute access %q is not supported", ident)
	}
	exp := r.exports[e.modID]
	if t, ok := exp.globals[attr]; ok {
		return t, mangle(e.modID, attr), nil
	}
	if _, ok := exp.funcs[attr]; ok {
		return "", "", fmt.Errorf("function %q cannot be used as a value", ident)
	}
	return "", "", fmt.Errorf("module %q has no attribute %q", mod, attr)
}

// resolveCall resolves a (possibly module-qualified) call target, returning
// the callee's signature and the mangled C function name to emit.
func (r *resolver) resolveCall(callee string) (funcSig, string, error) {
	if !strings.Contains(callee, ".") {
		e, ok := r.ns[callee]
		if !ok {
			return funcSig{}, "", fmt.Errorf("call to undefined function %q", callee)
		}
		if e.kind != nsFunc {
			return funcSig{}, "", fmt.Errorf("%q is not a function", callee)
		}
		return e.sig, e.mangled, nil
	}
	mod, fn, _ := strings.Cut(callee, ".")
	e, ok := r.ns[mod]
	if !ok || e.kind != nsModule {
		return funcSig{}, "", fmt.Errorf("undefined module %q in call %q", mod, callee)
	}
	exp := r.exports[e.modID]
	sig, ok := exp.funcs[fn]
	if !ok {
		return funcSig{}, "", fmt.Errorf("module %q has no function %q", mod, fn)
	}
	return sig, mangle(e.modID, fn), nil
}

func mangle(id, name string) string { return id + "__" + name }

// parsedModule is one module after Capy parsing: its ID, directory (for
// resolving its imports), and its decoded top-level AST nodes.
type parsedModule struct {
	id   string
	dir  string
	body []json.RawMessage
}

// lowerProgram lowers a parsed multi-module program into one IRProgram.
// pathToID maps each module's cleaned path to its ID so imports can be
// resolved to the module the bundler discovered for them.
func lowerProgram(mods []parsedModule, pathToID map[string]string, entry string) (domain.IRProgram, error) {
	// Pass 1: collect every module's exports (signatures + global types).
	exports := map[string]modExports{}
	for _, m := range mods {
		exp := modExports{globals: map[string]domain.IRType{}, funcs: map[string]funcSig{}}
		for _, raw := range m.body {
			typ, err := nodeType(raw)
			if err != nil {
				return domain.IRProgram{}, err
			}
			switch typ {
			case "FunctionDef":
				name, sig, err := readSignature(raw)
				if err != nil {
					return domain.IRProgram{}, fmt.Errorf("module %q: %w", m.id, err)
				}
				if _, dup := exp.funcs[name]; dup {
					return domain.IRProgram{}, fmt.Errorf("module %q: function %q is defined more than once", m.id, name)
				}
				exp.funcs[name] = sig
			case "AnnAssign":
				name, t, err := readGlobalSig(raw)
				if err != nil {
					return domain.IRProgram{}, fmt.Errorf("module %q: %w", m.id, err)
				}
				exp.globals[name] = t
			}
		}
		exports[m.id] = exp
	}

	// Pass 2: build each module's namespace and lower its bodies.
	var out domain.IRProgram
	out.Entry = entry
	for _, m := range mods {
		ns, err := buildNamespace(m, exports, pathToID)
		if err != nil {
			return domain.IRProgram{}, err
		}
		res := &resolver{self: m.id, exports: exports, ns: ns}

		unit := domain.IRModuleUnit{ID: m.id}
		ck := newChecker()
		ck.res = res
		ck.funcs = exports[m.id].funcs

		for _, raw := range m.body {
			typ, err := nodeType(raw)
			if err != nil {
				return domain.IRProgram{}, err
			}
			switch typ {
			case "FunctionDef":
				fn, err := ck.lowerFunc(raw)
				if err != nil {
					return domain.IRProgram{}, fmt.Errorf("module %q: %w", m.id, err)
				}
				fn.Name = mangle(m.id, fn.Name)
				unit.Funcs = append(unit.Funcs, fn)
			case "AnnAssign":
				g, stmt, err := ck.lowerProgramGlobal(m.id, raw)
				if err != nil {
					return domain.IRProgram{}, fmt.Errorf("module %q: %w", m.id, err)
				}
				unit.Globals = append(unit.Globals, g)
				unit.Init = append(unit.Init, stmt)
			case "Assign":
				stmt, err := ck.lowerProgramReassign(m.id, exports[m.id], raw)
				if err != nil {
					return domain.IRProgram{}, fmt.Errorf("module %q: %w", m.id, err)
				}
				unit.Init = append(unit.Init, stmt)
			case "Import", "ImportFrom":
				unit.Init = append(unit.Init, importInitStmts(m, raw, pathToID)...)
			case "Expr":
				stmt, err := ck.lowerTopExpr(raw)
				if err != nil {
					return domain.IRProgram{}, fmt.Errorf("module %q: %w", m.id, err)
				}
				unit.Init = append(unit.Init, stmt)
			case "Pass", "Decorator":
				// no runtime effect
			case "ClassDef":
				return domain.IRProgram{}, fmt.Errorf("module %q: classes are out of scope for the C-compile subset", m.id)
			default:
				return domain.IRProgram{}, fmt.Errorf("module %q: unsupported top-level statement %q", m.id, typ)
			}
		}
		out.Modules = append(out.Modules, unit)
	}
	return out, nil
}

// readGlobalSig extracts a module-level global's name and declared type from
// an AnnAssign node, without evaluating its initializer.
func readGlobalSig(raw json.RawMessage) (string, domain.IRType, error) {
	var n struct {
		Target     string `json:"target"`
		Annotation string `json:"annotation"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return "", "", err
	}
	t, err := parseType(n.Annotation)
	if err != nil {
		return "", "", err
	}
	return n.Target, t, nil
}

// lowerProgramGlobal lowers a module-level `x: T = v` into a file-scope
// declaration plus an assignment that runs inside the module's init.
func (c *checker) lowerProgramGlobal(modID string, raw json.RawMessage) (domain.IRGlobal, domain.IRStmt, error) {
	var n struct {
		Target     string `json:"target"`
		Annotation string `json:"annotation"`
		Value      string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRGlobal{}, domain.IRStmt{}, err
	}
	t, err := parseType(n.Annotation)
	if err != nil {
		return domain.IRGlobal{}, domain.IRStmt{}, err
	}
	init, err := c.parseCheckCoerce(n.Value, t, fmt.Sprintf("global %q", n.Target))
	if err != nil {
		return domain.IRGlobal{}, domain.IRStmt{}, err
	}
	name := mangle(modID, n.Target)
	g := domain.IRGlobal{Name: name, Type: t}
	stmt := domain.IRStmt{Kind: domain.StmtAssign, Name: name, Expr: init}
	return g, stmt, nil
}

// lowerProgramReassign lowers a module-level `x = v` (no annotation), which is
// only valid as a reassignment to a global already declared with a type.
func (c *checker) lowerProgramReassign(modID string, exp modExports, raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Target string `json:"target"`
		Value  string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	t, ok := exp.globals[n.Target]
	if !ok {
		return domain.IRStmt{}, fmt.Errorf("module-level variable %q must be type-annotated on first use (`%s: T = ...`)", n.Target, n.Target)
	}
	e, err := c.parseCheckCoerce(n.Value, t, fmt.Sprintf("assignment to %q", n.Target))
	if err != nil {
		return domain.IRStmt{}, err
	}
	return domain.IRStmt{Kind: domain.StmtAssign, Name: mangle(modID, n.Target), Expr: e}, nil
}

// lowerTopExpr lowers a bare top-level expression statement (e.g. the
// module's bottom-level `main()` call) that runs during init.
func (c *checker) lowerTopExpr(raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	e, err := c.parseCheck(n.Value)
	if err != nil {
		return domain.IRStmt{}, err
	}
	return domain.IRStmt{Kind: domain.StmtExpr, Expr: e}, nil
}

// importInitStmts turns an import statement into the init-order edges that
// ensure each referenced local module is initialized at this point in the
// body. External (unresolved) modules contribute no edge.
func importInitStmts(m parsedModule, raw json.RawMessage, pathToID map[string]string) []domain.IRStmt {
	var stmts []domain.IRStmt
	add := func(id string) {
		stmts = append(stmts, domain.IRStmt{Kind: domain.StmtInitModule, Name: id})
	}
	typ, _ := nodeType(raw)
	if typ == "Import" {
		var n struct {
			Names string `json:"names"`
		}
		_ = json.Unmarshal(raw, &n)
		for _, it := range parseImportItems(n.Names) {
			if id, ok := resolveModuleID(m.dir, it.name, pathToID); ok {
				add(id)
			}
		}
		return stmts
	}
	var n struct {
		Module string `json:"module"`
		Names  string `json:"names"`
	}
	_ = json.Unmarshal(raw, &n)
	if strings.Trim(n.Module, ".") == "" {
		// from . import a, b  -> the items are sibling modules
		for _, it := range parseImportItems(n.Names) {
			if id, ok := resolveModuleID(m.dir, it.name, pathToID); ok {
				add(id)
			}
		}
		return stmts
	}
	if id, ok := resolveModuleID(m.dir, n.Module, pathToID); ok {
		add(id)
	}
	return stmts
}

// buildNamespace assembles a module's namespace: its own functions and
// globals, plus every name its import statements bring in.
func buildNamespace(m parsedModule, exports map[string]modExports, pathToID map[string]string) (map[string]nsEntry, error) {
	ns := map[string]nsEntry{}
	exp := exports[m.id]
	for name, sig := range exp.funcs {
		ns[name] = nsEntry{kind: nsFunc, sig: sig, mangled: mangle(m.id, name)}
	}
	for name, t := range exp.globals {
		ns[name] = nsEntry{kind: nsGlobal, ty: t, mangled: mangle(m.id, name)}
	}
	for _, raw := range m.body {
		typ, err := nodeType(raw)
		if err != nil {
			return nil, err
		}
		switch typ {
		case "Import":
			var n struct {
				Names string `json:"names"`
			}
			_ = json.Unmarshal(raw, &n)
			for _, it := range parseImportItems(n.Names) {
				if id, ok := resolveModuleID(m.dir, it.name, pathToID); ok {
					ns[it.local()] = nsEntry{kind: nsModule, modID: id}
				}
			}
		case "ImportFrom":
			if err := bindImportFrom(m, raw, exports, pathToID, ns); err != nil {
				return nil, err
			}
		}
	}
	return ns, nil
}

func bindImportFrom(m parsedModule, raw json.RawMessage, exports map[string]modExports, pathToID map[string]string, ns map[string]nsEntry) error {
	var n struct {
		Module string `json:"module"`
		Names  string `json:"names"`
	}
	_ = json.Unmarshal(raw, &n)
	items := parseImportItems(n.Names)

	if strings.Trim(n.Module, ".") == "" {
		// from . import a, b  -> each item is a sibling module
		for _, it := range items {
			if id, ok := resolveModuleID(m.dir, it.name, pathToID); ok {
				ns[it.local()] = nsEntry{kind: nsModule, modID: id}
			}
		}
		return nil
	}
	modID, ok := resolveModuleID(m.dir, n.Module, pathToID)
	if !ok {
		return nil // external package (stdlib / third-party): tolerated, ignored
	}
	exp := exports[modID]
	for _, it := range items {
		switch {
		case it.name == "*":
			return fmt.Errorf("module %q: `from %s import *` is not supported", m.id, n.Module)
		case hasFunc(exp, it.name):
			ns[it.local()] = nsEntry{kind: nsFunc, sig: exp.funcs[it.name], mangled: mangle(modID, it.name)}
		case hasGlobal(exp, it.name):
			ns[it.local()] = nsEntry{kind: nsGlobal, ty: exp.globals[it.name], mangled: mangle(modID, it.name)}
		default:
			// Could be a submodule (from pkg import submod); bind it as a
			// module if such a file was discovered, else report the gap.
			if id, ok := resolveModuleID(m.dir, n.Module+"."+it.name, pathToID); ok {
				ns[it.local()] = nsEntry{kind: nsModule, modID: id}
				continue
			}
			return fmt.Errorf("module %q: cannot import name %q from %q", m.id, it.name, n.Module)
		}
	}
	return nil
}

func hasFunc(e modExports, name string) bool   { _, ok := e.funcs[name]; return ok }
func hasGlobal(e modExports, name string) bool { _, ok := e.globals[name]; return ok }

// importItem is one entry of an import list: its source name and optional
// `as` alias.
type importItem struct {
	name  string
	alias string
}

func (it importItem) local() string {
	if it.alias != "" {
		return it.alias
	}
	// `import a.b` binds the top package name; for our flat subset the
	// leading segment is the usable handle.
	if i := strings.IndexByte(it.name, '.'); i >= 0 {
		return it.name[:i]
	}
	return it.name
}

// parseImportItems parses a comma-separated import list ("a, b as c") into
// items, tolerating surrounding parentheses.
func parseImportItems(tail string) []importItem {
	tail = strings.TrimSpace(tail)
	tail = strings.TrimPrefix(tail, "(")
	tail = strings.TrimSuffix(tail, ")")
	var out []importItem
	for _, part := range strings.Split(tail, ",") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		it := importItem{name: fields[0]}
		if len(fields) >= 3 && fields[1] == "as" {
			it.alias = fields[2]
		}
		out = append(out, it)
	}
	return out
}

// resolveModuleID maps a module name imported from dir to the ID of the
// discovered module file, if it is local.
func resolveModuleID(dir, name string, pathToID map[string]string) (string, bool) {
	p := modulePath(dir, name)
	if p == "" {
		return "", false
	}
	id, ok := pathToID[filepath.Clean(p)]
	return id, ok
}
