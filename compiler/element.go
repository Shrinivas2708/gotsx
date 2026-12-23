package compiler

import (
	"fmt"
	"math"
	"strings"

	"github.com/Shrinivas2708/gotsx/html"
	"github.com/grafana/sobek/ast"
)

func set(names string) map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(names) {
		m[n] = true
	}
	return m
}

// Only elements and attributes that React writes in the plain way are listed.
// Others, such as img and input, have rules of their own in React.
var (
	elements = set(`a abbr address article aside b bdi bdo blockquote button caption cite code
		dd del details dfn dialog div dl dt em fieldset figcaption figure footer h1 h2 h3 h4 h5 h6
		header hgroup i ins kbd label legend li main mark menu nav ol output p q s samp search section
		small span strong sub summary sup table tbody td tfoot th thead time tr u ul var`)
	voidElements = set(`br hr wbr`)

	stringAttributes = set(`id title lang dir role width height type rel target name dateTime cite
		scope headers colSpan popoverTarget popoverTargetAction`)
	booleanAttributes = set(`disabled hidden open reversed`)
	attributeNames    = map[string]string{"className": "class", "tabIndex": "tabindex", "htmlFor": "for"}

	unitless = set(`animationIterationCount aspectRatio borderImageOutset borderImageSlice borderImageWidth
		boxFlex boxFlexGroup boxOrdinalGroup columnCount columns flex flexGrow flexPositive flexShrink
		flexNegative flexOrder gridArea gridRow gridRowEnd gridRowSpan gridRowStart gridColumn gridColumnEnd
		gridColumnSpan gridColumnStart fontWeight lineClamp lineHeight opacity order orphans scale tabSize
		widows zIndex zoom fillOpacity floodOpacity stopOpacity strokeDasharray strokeDashoffset
		strokeMiterlimit strokeOpacity strokeWidth`)
)

type prop struct {
	name string
	expr ast.Expression
}

func (g *gen) props(e ast.Expression) ([]prop, error) {
	object, ok := e.(*ast.ObjectLiteral)
	if !ok {
		return nil, g.m.unsupported(e, "these props are not supported")
	}
	var list []prop
	seen := map[string]bool{}
	for _, p := range object.Value {
		var next prop
		switch p := p.(type) {
		case *ast.PropertyShort:
			next = prop{p.Name.Name.String(), &p.Name}
		case *ast.PropertyKeyed:
			key, ok := p.Key.(*ast.StringLiteral)
			if !ok || p.Computed || p.Kind != ast.PropertyKindValue {
				return nil, g.m.unsupported(p, "this property is not supported")
			}
			next = prop{key.Value.String(), p.Value}
		default:
			return nil, g.m.unsupported(p, "spreading props is not supported")
		}
		if seen[next.name] {
			return nil, g.m.unsupported(p, "%s is set twice", next.name)
		}
		seen[next.name] = true
		list = append(list, next)
	}
	return list, nil
}

// jsx renders a call that esbuild made from a JSX element.
func (g *gen) jsx(e *ast.CallExpression, s *scope) error {
	props, err := g.props(e.ArgumentList[1])
	if err != nil {
		return err
	}
	if tag, ok := e.ArgumentList[0].(*ast.StringLiteral); ok {
		return g.element(e, tag.Value.String(), props, s)
	}
	if g.hook(e.ArgumentList[0], s) == "Fragment" {
		for _, p := range props {
			if p.name == "children" {
				return g.render(p.expr, s)
			}
		}
		return nil
	}
	component, err := g.eval(e.ArgumentList[0], s)
	if err != nil {
		return err
	}
	if component.kind != kFunc {
		return g.m.unsupported(e, "this component is not a function the compiler can read")
	}
	args := value{kind: kObj, props: map[string]value{}, scope: component.scope}
	for _, p := range props {
		var v value
		if list, ok := p.expr.(*ast.ArrayLiteral); ok && p.name == "children" {
			v = value{kind: kNode, node: list, scope: s}
		} else if v, err = g.eval(p.expr, s); err != nil {
			return err
		}
		args.props[p.name] = g.keep(v)
	}
	return g.call(component.node, args)
}

func (g *gen) element(at ast.Node, tag string, props []prop, s *scope) error {
	void := voidElements[tag]
	if !void && !elements[tag] {
		return g.m.unsupported(at, "<%s> is not supported", tag)
	}
	g.static = append(g.static, "<"+tag...)
	var children ast.Expression
	for _, p := range props {
		if p.name == "children" {
			children = p.expr
			continue
		}
		if err := g.attribute(tag, p, s); err != nil {
			return err
		}
	}
	if void {
		if children != nil {
			return g.m.unsupported(at, "<%s> cannot have children", tag)
		}
		g.static = append(g.static, "/>"...)
		g.state = no
		return nil
	}
	g.static = append(g.static, '>')
	g.state = no
	if children != nil {
		if err := g.render(children, s); err != nil {
			return err
		}
	}
	g.static = append(g.static, "</"+tag+">"...)
	g.state = no
	return nil
}

func (g *gen) attribute(tag string, p prop, s *scope) error {
	name := p.name
	if len(name) > 2 && strings.EqualFold(name[:2], "on") {
		return nil // React does not write event handlers.
	}
	if name == "style" {
		return g.style(p.expr, s)
	}
	data := strings.HasPrefix(name, "data-") || strings.HasPrefix(name, "aria-")
	out, renamed := attributeNames[name]
	if !renamed {
		out = name
	}
	url := name == "href"
	known := data || renamed || stringAttributes[name] || booleanAttributes[name] || (url && tag == "a")
	if !known || (tag == "button" && name == "name") || strings.ContainsAny(name, " \"'<>/=&") {
		return g.m.unsupported(p.expr, "the attribute %s on <%s> is not supported", name, tag)
	}
	v, err := g.eval(p.expr, s)
	if err != nil {
		return err
	}
	return g.attributeValue(p, out, v, data, url)
}

func (g *gen) attributeValue(p prop, name string, v value, data, url bool) error {
	switch {
	case v.kind == kNull:
		return nil
	case v.kind == kPtr:
		inner, err := g.pointee(p.expr, v)
		if err != nil {
			return err
		}
		return g.branch(v.expr+" != nil",
			func() error { return g.attributeValue(p, name, inner, data, url) },
			func() error { return nil })
	case booleanAttributes[p.name]:
		cond, err := g.truthy(p.expr, g.keep(v))
		if err != nil {
			return err
		}
		return g.branch(cond,
			func() error { g.static = append(g.static, " "+name+`=""`...); return nil },
			func() error { return nil })
	case v.kind == kBool && !data:
		return nil
	}
	g.static = append(g.static, " "+name+`="`...)
	switch {
	case v.kind == kStr && url && v.lit:
		g.static = html.AppendURL(g.static, v.str)
	case v.kind == kStr && url:
		g.writef("b = html.AppendURL(b, %s)", v.expr)
	case v.kind == kStr && v.lit:
		g.static = html.AppendText(g.static, v.str)
	case v.kind == kStr:
		g.writef("b = html.AppendText(b, %s)", v.expr)
	case v.kind == kNum:
		g.number(v)
	case v.kind == kBool:
		if err := g.branch(v.expr,
			func() error { g.static = append(g.static, "true"...); return nil },
			func() error { g.static = append(g.static, "false"...); return nil }); err != nil {
			return err
		}
	default:
		return g.m.unsupported(p.expr, "this value is not supported for %s", p.name)
	}
	g.static = append(g.static, '"')
	return nil
}

func (g *gen) style(e ast.Expression, s *scope) error {
	list, err := g.props(e)
	if err != nil {
		return err
	}
	open := false
	for _, p := range list {
		v, err := g.eval(p.expr, s)
		if err != nil {
			return err
		}
		if v.kind == kNull || v.kind == kBool || (v.lit && v.kind == kStr && v.str == "") {
			continue
		}
		if strings.Contains(p.name, "-") || strings.HasPrefix(p.name, "ms") {
			return g.m.unsupported(p.expr, "the style name %s is not supported", p.name)
		}
		if v.kind != kNum && (v.kind != kStr || !v.lit) {
			return g.m.unsupported(p.expr, "a style must be a number or a constant string")
		}
		if open {
			g.static = append(g.static, ';')
		} else {
			g.static = append(g.static, ` style="`...)
			open = true
		}
		g.static = append(html.AppendText(g.static, cssName(p.name)), ':')
		if v.kind == kStr {
			g.static = html.AppendText(g.static, strings.TrimSpace(v.str))
			continue
		}
		v = g.keep(v)
		g.number(v)
		switch {
		case unitless[p.name]:
		case !v.lit:
			g.writef("if %s != 0 {\nb = append(b, \"px\"...)\n}", v.expr)
		case v.num != 0 && !math.IsNaN(v.num):
			g.static = append(g.static, "px"...)
		}
	}
	if open {
		g.static = append(g.static, '"')
	}
	return nil
}

func cssName(name string) string {
	var out strings.Builder
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			fmt.Fprintf(&out, "-%c", r+'a'-'A')
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
