package orchusecases

import (
	"fmt"
	"strings"
	"unicode"

	"pythoncompiler/domain"
)

// This file turns the raw expression text the Capy grammar captures (e.g.
// "fib(n - 1) + fib(n - 2)") into a structured, untyped IRExpr tree. The
// checker (typecheck.go) annotates it with types afterwards. Together they
// are the compiler's real expression front-end — Capy parses statements,
// this parses expressions.

type tokKind int

const (
	tEOF tokKind = iota
	tInt
	tFloat
	tString
	tName
	tOp     // + - * / // % ** == != <= >= < > = ( ) ,
	tKeyword // and or not True False None
)

type token struct {
	kind tokKind
	text string
}

func lexExpr(s string) ([]token, error) {
	var toks []token
	rs := []rune(s)
	i, n := 0, len(rs)
	isNameStart := func(r rune) bool { return r == '_' || unicode.IsLetter(r) }
	isNamePart := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i < n {
		r := rs[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case r == '"' || r == '\'':
			quote := r
			i++
			var sb strings.Builder
			for i < n && rs[i] != quote {
				if rs[i] == '\\' && i+1 < n {
					sb.WriteRune(rs[i])
					sb.WriteRune(rs[i+1])
					i += 2
					continue
				}
				sb.WriteRune(rs[i])
				i++
			}
			if i >= n {
				return nil, fmt.Errorf("unterminated string literal")
			}
			i++ // closing quote
			toks = append(toks, token{tString, sb.String()})
		case unicode.IsDigit(r) || (r == '.' && i+1 < n && unicode.IsDigit(rs[i+1])):
			start := i
			isFloat := false
			for i < n && (unicode.IsDigit(rs[i]) || rs[i] == '.' || rs[i] == '_') {
				if rs[i] == '.' {
					isFloat = true
				}
				i++
			}
			text := strings.ReplaceAll(string(rs[start:i]), "_", "")
			if isFloat {
				toks = append(toks, token{tFloat, text})
			} else {
				toks = append(toks, token{tInt, text})
			}
		case isNameStart(r):
			start := i
			for i < n && isNamePart(rs[i]) {
				i++
			}
			word := string(rs[start:i])
			switch word {
			case "and", "or", "not", "True", "False", "None", "if", "else":
				toks = append(toks, token{tKeyword, word})
			default:
				toks = append(toks, token{tName, word})
			}
		default:
			// Multi-char operators first.
			two := ""
			if i+1 < n {
				two = string(rs[i : i+2])
			}
			switch two {
			case "**", "//", "==", "!=", "<=", ">=":
				toks = append(toks, token{tOp, two})
				i += 2
				continue
			}
			switch r {
			case '+', '-', '*', '/', '%', '<', '>', '(', ')', ',', '=', '.':
				toks = append(toks, token{tOp, string(r)})
				i++
			default:
				return nil, fmt.Errorf("unexpected character %q in expression", string(r))
			}
		}
	}
	toks = append(toks, token{tEOF, ""})
	return toks, nil
}

type exprParser struct {
	toks []token
	pos  int
}

// parseExpr parses a complete subset expression from raw text.
func parseExpr(text string) (domain.IRExpr, error) {
	toks, err := lexExpr(text)
	if err != nil {
		return nil, err
	}
	p := &exprParser{toks: toks}
	e, err := p.parseTernary()
	if err != nil {
		return nil, err
	}
	if p.cur().kind != tEOF {
		return nil, fmt.Errorf("unexpected %q after expression", p.cur().text)
	}
	return e, nil
}

func (p *exprParser) cur() token  { return p.toks[p.pos] }
func (p *exprParser) next() token { t := p.toks[p.pos]; p.pos++; return t }

func (p *exprParser) isOp(s string) bool {
	return p.cur().kind == tOp && p.cur().text == s
}
func (p *exprParser) isKw(s string) bool {
	return p.cur().kind == tKeyword && p.cur().text == s
}

// parseTernary is the lowest-precedence level: Python's conditional
// expression `A if C else B`. The value (A) and condition (C) parse as
// or-expressions; the else-branch (B) recurses, so `a if c else b if d else e`
// right-associates exactly as in Python.
func (p *exprParser) parseTernary() (domain.IRExpr, error) {
	then, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if !p.isKw("if") {
		return then, nil
	}
	p.next() // consume 'if'
	cond, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if !p.isKw("else") {
		return nil, fmt.Errorf("conditional expression needs an 'else'")
	}
	p.next() // consume 'else'
	els, err := p.parseTernary()
	if err != nil {
		return nil, err
	}
	return &domain.Ternary{C: cond, Then: then, Else: els}, nil
}

func (p *exprParser) parseOr() (domain.IRExpr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.isKw("or") {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &domain.Binary{Op: "or", L: left, R: right}
	}
	return left, nil
}

func (p *exprParser) parseAnd() (domain.IRExpr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.isKw("and") {
		p.next()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &domain.Binary{Op: "and", L: left, R: right}
	}
	return left, nil
}

func (p *exprParser) parseNot() (domain.IRExpr, error) {
	if p.isKw("not") {
		p.next()
		x, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &domain.Unary{Op: "not", X: x}, nil
	}
	return p.parseCmp()
}

var cmpOps = map[string]bool{"==": true, "!=": true, "<": true, "<=": true, ">": true, ">=": true}

// parseCmp handles comparison operators, including Python's chained form
// `a < b < c`, which is equivalent to `(a < b) and (b < c)`. Each adjacent
// pair becomes one comparison and the pairs are joined with `and`. The middle
// operands are emitted in both pairs, so for exact CPython equivalence they
// should be side-effect-free (variables/literals) — which is the normal case.
func (p *exprParser) parseCmp() (domain.IRExpr, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	if !(p.cur().kind == tOp && cmpOps[p.cur().text]) {
		return left, nil
	}
	var result domain.IRExpr
	for p.cur().kind == tOp && cmpOps[p.cur().text] {
		op := p.next().text
		right, err := p.parseAdd()
		if err != nil {
			return nil, err
		}
		term := &domain.Binary{Op: op, L: left, R: right}
		if result == nil {
			result = term
		} else {
			result = &domain.Binary{Op: "and", L: result, R: term}
		}
		left = right
	}
	return result, nil
}

func (p *exprParser) parseAdd() (domain.IRExpr, error) {
	left, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.next().text
		right, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		left = &domain.Binary{Op: op, L: left, R: right}
	}
	return left, nil
}

func (p *exprParser) parseMul() (domain.IRExpr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.isOp("*") || p.isOp("/") || p.isOp("//") || p.isOp("%") {
		op := p.next().text
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &domain.Binary{Op: op, L: left, R: right}
	}
	return left, nil
}

func (p *exprParser) parseUnary() (domain.IRExpr, error) {
	if p.isOp("-") {
		p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &domain.Unary{Op: "-", X: x}, nil
	}
	if p.isOp("+") { // unary plus: no-op
		p.next()
		return p.parseUnary()
	}
	return p.parsePow()
}

func (p *exprParser) parsePow() (domain.IRExpr, error) {
	base, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	if p.isOp("**") {
		p.next()
		exp, err := p.parseUnary() // right-associative, binds unary on rhs
		if err != nil {
			return nil, err
		}
		return &domain.Binary{Op: "**", L: base, R: exp}, nil
	}
	return base, nil
}

func (p *exprParser) parsePrimary() (domain.IRExpr, error) {
	t := p.cur()
	switch {
	case p.isOp("("):
		p.next()
		e, err := p.parseTernary()
		if err != nil {
			return nil, err
		}
		if !p.isOp(")") {
			return nil, fmt.Errorf("expected ')'")
		}
		p.next()
		return e, nil
	case t.kind == tInt:
		p.next()
		return &domain.IntLit{Text: t.text}, nil
	case t.kind == tFloat:
		p.next()
		return &domain.FloatLit{Text: t.text}, nil
	case t.kind == tString:
		p.next()
		return &domain.StrLit{Val: t.text}, nil
	case t.kind == tKeyword && (t.text == "True" || t.text == "False"):
		p.next()
		return &domain.BoolLit{Val: t.text == "True"}, nil
	case t.kind == tKeyword && t.text == "None":
		return nil, fmt.Errorf("None is not supported in expressions in the compile subset")
	case t.kind == tName:
		p.next()
		// Absorb a dotted module-qualified reference (a.b, a.b.c). The
		// checker resolves the leading segment to an imported module and
		// rewrites the whole dotted name to a mangled C identifier.
		name := t.text
		for p.isOp(".") {
			p.next()
			seg := p.cur()
			if seg.kind != tName {
				return nil, fmt.Errorf("expected a name after '.'")
			}
			p.next()
			name += "." + seg.text
		}
		if p.isOp("(") {
			return p.parseCall(name)
		}
		return &domain.Name{Ident: name}, nil
	default:
		if t.kind == tEOF {
			return nil, fmt.Errorf("unexpected end of expression")
		}
		return nil, fmt.Errorf("unexpected token %q", t.text)
	}
}

func (p *exprParser) parseCall(name string) (domain.IRExpr, error) {
	p.next() // consume '('
	var args []domain.IRExpr
	var argNames []string
	sawKeyword := false
	if !p.isOp(")") {
		for {
			// Keyword argument: a bare name immediately followed by a single
			// '=' (the lexer keeps '==' distinct, so this never eats a
			// comparison). Once a keyword arg appears, no positional may follow.
			if p.cur().kind == tName && p.peekIsOp("=") {
				kw := p.next().text
				p.next() // consume '='
				v, err := p.parseTernary()
				if err != nil {
					return nil, err
				}
				args = append(args, v)
				argNames = append(argNames, kw)
				sawKeyword = true
			} else {
				if sawKeyword {
					return nil, fmt.Errorf("positional argument after keyword argument in call to %s", name)
				}
				a, err := p.parseTernary()
				if err != nil {
					return nil, err
				}
				args = append(args, a)
				argNames = append(argNames, "")
			}
			if p.isOp(",") {
				p.next()
				continue
			}
			break
		}
	}
	if !p.isOp(")") {
		return nil, fmt.Errorf("expected ')' to close call to %s", name)
	}
	p.next()
	if !sawKeyword {
		argNames = nil // keep the common positional case allocation-free
	}
	return &domain.Call{Callee: name, Args: args, ArgNames: argNames}, nil
}

// peekIsOp reports whether the token after the current one is operator s.
func (p *exprParser) peekIsOp(s string) bool {
	if p.pos+1 >= len(p.toks) {
		return false
	}
	t := p.toks[p.pos+1]
	return t.kind == tOp && t.text == s
}
