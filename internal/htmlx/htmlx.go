// Package htmlx is a small, zero-dependency, compile-time typed HTML builder.
// Text and attribute values are always HTML-escaped; raw HTML/SVG and JSON data
// blocks must use explicit constructors (Raw, DataScript, InlineScript).
package htmlx

import (
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"
)

type nodeKind uint8

const (
	kindEmpty nodeKind = iota
	kindAttr
	kindFlag
	kindText
	kindRaw
	kindGroup
	kindElem
)

// Node is an immutable HTML tree item: an element, text node, raw fragment,
// group of nodes, or attribute. Zero-value Node{} renders nothing.
type Node struct {
	kind     nodeKind
	name     string
	val      string
	children []Node
}

// Void HTML5 elements that must not emit a closing tag.
// SVG shapes (<path>, <circle>, <line>, <rect>) are intentionally NOT void here
// so inline <svg> markup parses identically across HTML5 parsers.
func isVoidTag(tag string) bool {
	switch tag {
	case "area", "base", "br", "col", "embed", "hr", "img", "input",
		"link", "meta", "param", "source", "track", "wbr":
		return true
	default:
		return false
	}
}

// El creates an HTML or SVG element with mixed attributes and child nodes.
func El(tag string, items ...Node) Node {
	return Node{kind: kindElem, name: tag, children: items}
}

// Frag groups multiple nodes (attributes or children) without a wrapper tag.
func Frag(items ...Node) Node {
	if len(items) == 0 {
		return Node{}
	}
	return Node{kind: kindGroup, children: items}
}

// Text creates an HTML-escaped text node.
func Text(s string) Node {
	if s == "" {
		return Node{}
	}
	return Node{kind: kindText, val: s}
}

// Textf formats and HTML-escapes text.
func Textf(format string, args ...any) Node {
	return Text(fmt.Sprintf(format, args...))
}

// Int renders an integer as a text node.
func Int(v int) Node {
	return Node{kind: kindRaw, val: strconv.Itoa(v)}
}

// Raw emits trusted HTML/SVG verbatim without escaping.
func Raw(trustedHTML string) Node {
	if trustedHTML == "" {
		return Node{}
	}
	return Node{kind: kindRaw, val: trustedHTML}
}

// RawBytes emits trusted HTML/SVG bytes verbatim without escaping.
func RawBytes(trustedHTML []byte) Node {
	if len(trustedHTML) == 0 {
		return Node{}
	}
	return Node{kind: kindRaw, val: string(trustedHTML)}
}

// Attr creates an HTML attribute whose value is escaped on render.
func Attr(name, val string) Node {
	if name == "" {
		return Node{}
	}
	return Node{kind: kindAttr, name: name, val: val}
}

// AttrInt creates an integer-valued HTML attribute.
func AttrInt(name string, val int) Node {
	return Attr(name, strconv.Itoa(val))
}

// Flag creates a boolean HTML attribute rendered only when on is true.
func Flag(name string, on bool) Node {
	if !on || name == "" {
		return Node{}
	}
	return Node{kind: kindFlag, name: name}
}

// DataScript emits <script type="application/json" data-m30-json="name">...</script>
// with "</" and "<!--" safely escaped so embedded strings cannot close the script tag.
func DataScript(name string, v any) Node {
	b, err := json.Marshal(v)
	if err != nil {
		b = []byte("null")
	}
	safe := strings.ReplaceAll(string(b), "</", `<\/`)
	safe = strings.ReplaceAll(safe, "<!--", `<\!--`)
	return El("script",
		Attr("type", "application/json"),
		Attr("data-m30-json", name),
		Raw(safe),
	)
}

// InlineScript emits an inline <script> tag containing trusted embedded JS.
func InlineScript(js []byte) Node {
	if len(js) == 0 {
		return Node{}
	}
	return El("script", Raw(string(js)))
}

// If returns node when cond is true, otherwise an empty Node.
func If(cond bool, node Node) Node {
	if cond {
		return node
	}
	return Node{}
}

// IfElse returns a when cond is true, otherwise b.
func IfElse(cond bool, a, b Node) Node {
	if cond {
		return a
	}
	return b
}

// IfFn evaluates fn only when cond is true.
func IfFn(cond bool, fn func() Node) Node {
	if cond {
		return fn()
	}
	return Node{}
}

// Map transforms a slice into a group of nodes.
func Map[T any](items []T, fn func(T) Node) Node {
	if len(items) == 0 {
		return Node{}
	}
	out := make([]Node, 0, len(items))
	for _, it := range items {
		out = append(out, fn(it))
	}
	return Frag(out...)
}

// MapIdx transforms a slice with index into a group of nodes.
func MapIdx[T any](items []T, fn func(int, T) Node) Node {
	if len(items) == 0 {
		return Node{}
	}
	out := make([]Node, 0, len(items))
	for i, it := range items {
		out = append(out, fn(i, it))
	}
	return Frag(out...)
}

// WriteTo renders n into b.
func (n Node) WriteTo(b *strings.Builder) {
	switch n.kind {
	case kindEmpty, kindAttr, kindFlag:
		return
	case kindText:
		b.WriteString(html.EscapeString(n.val))
	case kindRaw:
		b.WriteString(n.val)
	case kindGroup:
		for _, ch := range n.children {
			ch.WriteTo(b)
		}
	case kindElem:
		b.WriteByte('<')
		b.WriteString(n.name)
		writeAttrs(b, n.children)
		b.WriteByte('>')
		if isVoidTag(n.name) {
			return
		}
		writeChildren(b, n.children)
		b.WriteString("</")
		b.WriteString(n.name)
		b.WriteByte('>')
	}
}

func writeAttrs(b *strings.Builder, items []Node) {
	for _, it := range items {
		switch it.kind {
		case kindAttr:
			b.WriteByte(' ')
			b.WriteString(it.name)
			b.WriteString(`="`)
			b.WriteString(html.EscapeString(it.val))
			b.WriteByte('"')
		case kindFlag:
			b.WriteByte(' ')
			b.WriteString(it.name)
		case kindGroup:
			writeAttrs(b, it.children)
		}
	}
}

func writeChildren(b *strings.Builder, items []Node) {
	for _, it := range items {
		switch it.kind {
		case kindEmpty, kindAttr, kindFlag:
			continue
		case kindGroup:
			writeChildren(b, it.children)
		default:
			it.WriteTo(b)
		}
	}
}

// String renders n as an HTML string.
func (n Node) String() string {
	var b strings.Builder
	n.WriteTo(&b)
	return b.String()
}

// Bytes renders n as a UTF-8 HTML byte slice.
func (n Node) Bytes() []byte {
	return []byte(n.String())
}

// ---- Common attributes ----

// Class joins non-empty class tokens with single spaces.
func Class(tokens ...string) Node {
	var parts []string
	for _, tok := range tokens {
		if t := strings.TrimSpace(tok); t != "" {
			parts = append(parts, t)
		}
	}
	if len(parts) == 0 {
		return Node{}
	}
	return Attr("class", strings.Join(parts, " "))
}

func ID(v string) Node          { return Attr("id", v) }
func Href(v string) Node        { return Attr("href", v) }
func Src(v string) Node         { return Attr("src", v) }
func Type(v string) Node        { return Attr("type", v) }
func Name(v string) Node        { return Attr("name", v) }
func Value(v string) Node       { return Attr("value", v) }
func Placeholder(v string) Node { return Attr("placeholder", v) }
func Action(v string) Node      { return Attr("action", v) }
func Method(v string) Node      { return Attr("method", v) }
func Role(v string) Node        { return Attr("role", v) }
func TitleAttr(v string) Node   { return Attr("title", v) }
func Style(v string) Node       { return Attr("style", v) }
func For(v string) Node         { return Attr("for", v) }
func Target(v string) Node      { return Attr("target", v) }
func Rel(v string) Node         { return Attr("rel", v) }
func LangAttr(v string) Node    { return Attr("lang", v) }
func DirAttr(v string) Node     { return Attr("dir", v) }
func AriaLabel(v string) Node   { return Attr("aria-label", v) }
func AriaCurrent(v string) Node { return Attr("aria-current", v) }
func AriaHidden(v string) Node  { return Attr("aria-hidden", v) }
func Data(k, v string) Node     { return Attr("data-"+k, v) }
func DataFlag(k string, on bool) Node {
	return Flag("data-"+k, on)
}

func Checked(on bool) Node    { return Flag("checked", on) }
func Selected(on bool) Node   { return Flag("selected", on) }
func Disabled(on bool) Node   { return Flag("disabled", on) }
func Required(on bool) Node   { return Flag("required", on) }
func ReadOnly(on bool) Node   { return Flag("readonly", on) }
func Hidden(on bool) Node     { return Flag("hidden", on) }
func Open(on bool) Node       { return Flag("open", on) }
func Autofocus(on bool) Node  { return Flag("autofocus", on) }
func Novalidate(on bool) Node { return Flag("novalidate", on) }

// ---- Common elements ----

func Div(items ...Node) Node      { return El("div", items...) }
func Span(items ...Node) Node     { return El("span", items...) }
func P(items ...Node) Node        { return El("p", items...) }
func A(items ...Node) Node        { return El("a", items...) }
func Button(items ...Node) Node   { return El("button", items...) }
func Form(items ...Node) Node     { return El("form", items...) }
func Input(items ...Node) Node    { return El("input", items...) }
func Select(items ...Node) Node   { return El("select", items...) }
func Option(items ...Node) Node   { return El("option", items...) }
func Textarea(items ...Node) Node { return El("textarea", items...) }
func Label(items ...Node) Node    { return El("label", items...) }
func Output(items ...Node) Node   { return El("output", items...) }
func Dialog(items ...Node) Node   { return El("dialog", items...) }
func Details(items ...Node) Node  { return El("details", items...) }
func Summary(items ...Node) Node  { return El("summary", items...) }
func Header(items ...Node) Node   { return El("header", items...) }
func Main(items ...Node) Node     { return El("main", items...) }
func Section(items ...Node) Node  { return El("section", items...) }
func Nav(items ...Node) Node      { return El("nav", items...) }
func Footer(items ...Node) Node   { return El("footer", items...) }
func Article(items ...Node) Node  { return El("article", items...) }
func H1(items ...Node) Node       { return El("h1", items...) }
func H2(items ...Node) Node       { return El("h2", items...) }
func H3(items ...Node) Node       { return El("h3", items...) }
func Ul(items ...Node) Node       { return El("ul", items...) }
func Ol(items ...Node) Node       { return El("ol", items...) }
func Li(items ...Node) Node       { return El("li", items...) }
func Small(items ...Node) Node    { return El("small", items...) }
func Strong(items ...Node) Node   { return El("strong", items...) }
func B(items ...Node) Node        { return El("b", items...) }
func Code(items ...Node) Node     { return El("code", items...) }
func Img(items ...Node) Node      { return El("img", items...) }
func Br(items ...Node) Node       { return El("br", items...) }
func Hr(items ...Node) Node       { return El("hr", items...) }
func Meta(items ...Node) Node     { return El("meta", items...) }
func Link(items ...Node) Node     { return El("link", items...) }
func Script(items ...Node) Node   { return El("script", items...) }
func Title(items ...Node) Node    { return El("title", items...) }
func Svg(items ...Node) Node      { return El("svg", items...) }
