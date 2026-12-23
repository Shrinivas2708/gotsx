package compiler

import (
	"fmt"
	"math"
	"reflect"
	"strconv"

	"github.com/Shrinivas2708/gotsx/html"
	"github.com/grafana/sobek/ast"
	"github.com/grafana/sobek/token"
)

func jsonTag(tag string) string { return reflect.StructTag(tag).Get("json") }

func str(s string) value   { return value{kind: kStr, lit: true, str: s, expr: strconv.Quote(s)} }
func boolean(b bool) value { return value{kind: kBool, lit: true, yes: b, expr: strconv.FormatBool(b)} }

// eval evaluates an expression, adding statements for the parts that need them.
func (g *gen) eval(e ast.Expression, s *scope) (value, error) {
	switch e := e.(type) {
	case *ast.StringLiteral:
		return str(e.Value.String()), nil
	case *ast.BooleanLiteral:
		return boolean(e.Value), nil
	case *ast.NullLiteral:
		return value{}, nil
	case *ast.NumberLiteral:
		switch n := e.Value.(type) {
		case int64:
			return g.num(e, float64(n))
		case float64:
			return g.num(e, n)
		}
	case *ast.ArrowFunctionLiteral, *ast.FunctionLiteral:
		return value{kind: kFunc, node: e, scope: s}, nil
	case *ast.Identifier:
		name := e.Name.String()
		if v, ok := s.find(name); ok {
			return v, nil
		}
		if d, ok := g.m.decls[name]; ok {
			return g.eval(d, nil)
		}
		if name == "undefined" {
			return value{}, nil
		}
		return value{}, g.m.unsupported(e, "%s is not available on the server", name)
	case *ast.DotExpression:
		v, err := g.eval(e.Left, s)
		if err != nil {
			return value{}, err
		}
		return g.field(e, v, e.Identifier.Name.String())
	case *ast.TemplateLiteral:
		if e.Tag != nil {
			break
		}
		out := str(e.Elements[0].Parsed.String())
		for i, x := range e.Expressions {
			v, err := g.eval(x, s)
			if err != nil {
				return value{}, err
			}
			if out, err = g.concat(x, out, v); err != nil {
				return value{}, err
			}
			if out, err = g.concat(x, out, str(e.Elements[i+1].Parsed.String())); err != nil {
				return value{}, err
			}
		}
		return out, nil
	case *ast.UnaryExpression:
		if _, constant := e.Operand.(*ast.NumberLiteral); constant && e.Operator == token.VOID {
			return value{}, nil // esbuild writes undefined as void 0.
		}
		if e.Operator != token.NOT && e.Operator != token.MINUS {
			break
		}
		v, err := g.eval(e.Operand, s)
		if err != nil {
			return value{}, err
		}
		if e.Operator == token.MINUS {
			if v.kind != kNum {
				break
			}
			if v.lit {
				return g.num(e, -v.num)
			}
			return value{kind: kNum, expr: "(-" + float(v) + ")"}, nil
		}
		cond, err := g.truthy(e, g.keep(v))
		if err != nil {
			return value{}, err
		}
		return condition("!(" + cond + ")"), nil
	case *ast.BinaryExpression:
		return g.binary(e, s)
	case *ast.ConditionalExpression:
		return g.choose(e, s)
	case *ast.CallExpression:
		switch g.hook(e.Callee, s) {
		case "jsx", "jsxs":
			return value{kind: kNode, node: e, scope: s}, nil
		}
		if dot, ok := e.Callee.(*ast.DotExpression); ok {
			switch dot.Identifier.Name {
			case "map":
				return value{kind: kNode, node: e, scope: s}, nil
			case "toFixed":
				return g.toFixed(e, dot.Left, s)
			}
		}
	}
	return value{}, g.m.unsupported(e, "this expression is not supported")
}

func (g *gen) num(at ast.Node, f float64) (value, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) || (f == 0 && math.Signbit(f)) {
		return value{}, g.m.unsupported(at, "this number is not supported")
	}
	return value{kind: kNum, lit: true, num: f, expr: "float64(" + strconv.FormatFloat(f, 'g', -1, 64) + ")"}, nil
}

func condition(expr string) value {
	switch expr {
	case yes, "!(false)":
		return boolean(true)
	case no, "!(true)":
		return boolean(false)
	}
	return value{kind: kBool, expr: expr}
}

func float(v value) string {
	if v.integer {
		return "float64(" + v.expr + ")"
	}
	return v.expr
}

func (g *gen) binary(e *ast.BinaryExpression, s *scope) (value, error) {
	a, err := g.eval(e.Left, s)
	if err != nil {
		return value{}, err
	}
	if e.Operator == token.LOGICAL_AND || e.Operator == token.LOGICAL_OR {
		return g.logical(e, a, s)
	}
	b, err := g.eval(e.Right, s)
	if err != nil {
		return value{}, err
	}
	numbers := a.kind == kNum && b.kind == kNum
	switch e.Operator {
	case token.PLUS:
		if !numbers {
			return g.concat(e, a, b)
		}
		fallthrough
	case token.MINUS, token.MULTIPLY, token.SLASH:
		if !numbers {
			break
		}
		if a.lit && b.lit {
			switch e.Operator {
			case token.PLUS:
				return g.num(e, a.num+b.num)
			case token.MINUS:
				return g.num(e, a.num-b.num)
			case token.MULTIPLY:
				return g.num(e, a.num*b.num)
			default:
				return g.num(e, a.num/b.num)
			}
		}
		// The conversion stops Go from fusing operations, which would round differently.
		return value{kind: kNum, expr: fmt.Sprintf("float64(%s %s %s)", float(a), e.Operator, float(b))}, nil
	case token.LESS, token.GREATER, token.LESS_OR_EQUAL, token.GREATER_OR_EQUAL:
		if numbers {
			return value{kind: kBool, expr: fmt.Sprintf("(%s %s %s)", float(a), e.Operator, float(b))}, nil
		}
	case token.STRICT_EQUAL, token.STRICT_NOT_EQUAL:
		op := "=="
		if e.Operator == token.STRICT_NOT_EQUAL {
			op = "!="
		}
		if numbers || (a.kind == b.kind && (a.kind == kStr || a.kind == kBool)) {
			return value{kind: kBool, expr: fmt.Sprintf("(%s %s %s)", float(a), op, float(b))}, nil
		}
	}
	return value{}, g.m.unsupported(e, "%s is not supported on these values", e.Operator)
}

// logical evaluates && and || between two booleans.
func (g *gen) logical(e *ast.BinaryExpression, a value, s *scope) (value, error) {
	var b value
	code, err := g.capture(func() (err error) {
		b, err = g.eval(e.Right, s)
		return err
	})
	if err != nil {
		return value{}, err
	}
	if a.kind != kBool || b.kind != kBool {
		return value{}, g.m.unsupported(e, "%s is only supported between booleans here", e.Operator)
	}
	op := e.Operator.String()
	if code == "" {
		return value{kind: kBool, expr: fmt.Sprintf("(%s %s %s)", a.expr, op, b.expr)}, nil
	}
	name, enter := g.name("v"), ""
	if e.Operator == token.LOGICAL_OR {
		enter = "!"
	}
	fmt.Fprintf(&g.buf, "%s := bool(%s)\nif %s%s {\n%s%s = %s\n}\n", name, a.expr, enter, name, code, name, b.expr)
	return value{kind: kBool, expr: name}, nil
}

// choose evaluates cond ? a : b to a plain value, or leaves it to be rendered.
func (g *gen) choose(e *ast.ConditionalExpression, s *scope) (value, error) {
	var a, b value
	before := g.buf.Len()
	cond, err := g.test(e.Test, s)
	if err != nil {
		return value{}, err
	}
	codeA, errA := g.capture(func() (err error) { a, err = g.eval(e.Consequent, s); return err })
	codeB, errB := g.capture(func() (err error) { b, err = g.eval(e.Alternate, s); return err })
	if errA != nil {
		return value{}, errA
	}
	if errB != nil {
		return value{}, errB
	}
	var typ, exprA, exprB = "", a.expr, b.expr
	if a.kind == b.kind {
		switch a.kind {
		case kStr:
			typ = "string"
		case kBool:
			typ = "bool"
		case kNum:
			typ, exprA, exprB = "float64", float(a), float(b)
		}
	}
	if typ == "" {
		g.buf.Truncate(before)
		return value{kind: kNode, node: e, scope: s}, nil
	}
	name := g.name("v")
	fmt.Fprintf(&g.buf, "var %s %s\nif %s {\n%s%s = %s\n} else {\n%s%s = %s\n}\n",
		name, typ, cond, codeA, name, exprA, codeB, name, exprB)
	return value{kind: a.kind, expr: name}, nil
}

func (g *gen) concat(at ast.Node, a, b value) (value, error) {
	x, err := g.toString(at, a)
	if err != nil {
		return value{}, err
	}
	y, err := g.toString(at, b)
	if err != nil {
		return value{}, err
	}
	switch {
	case x.lit && y.lit:
		return str(x.str + y.str), nil
	case x.lit && x.str == "":
		return y, nil
	case y.lit && y.str == "":
		return x, nil
	}
	return value{kind: kStr, expr: "(" + x.expr + " + " + y.expr + ")"}, nil
}

func (g *gen) toString(at ast.Node, v value) (value, error) {
	switch {
	case v.kind == kStr:
		return v, nil
	case v.kind == kNum && v.lit:
		return str(html.Number(v.num)), nil
	case v.kind == kNum:
		return value{kind: kStr, expr: "html.Number(" + float(v) + ")"}, nil
	}
	return value{}, g.m.unsupported(at, "turning this value into a string is not supported")
}

func (g *gen) toFixed(e *ast.CallExpression, number ast.Expression, s *scope) (value, error) {
	v, err := g.eval(number, s)
	if err != nil {
		return value{}, err
	}
	digits := value{num: 0, kind: kNum, lit: true}
	if len(e.ArgumentList) > 0 {
		if digits, err = g.eval(e.ArgumentList[0], s); err != nil {
			return value{}, err
		}
	}
	d := int(digits.num)
	if v.kind != kNum || digits.kind != kNum || !digits.lit || float64(d) != digits.num || d < 0 || d > 100 {
		return value{}, g.m.unsupported(e, "toFixed needs a number and a constant from 0 to 100")
	}
	if v.lit {
		return str(html.Fixed(v.num, d)), nil
	}
	return value{kind: kStr, expr: fmt.Sprintf("html.Fixed(%s, %d)", float(v), d)}, nil
}
