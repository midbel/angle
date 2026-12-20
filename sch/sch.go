package sch

import (
	"io"

	"github.com/midbel/angle/dispatch"
	"github.com/midbel/angle/xml"
	"github.com/midbel/angle/xpath"
)

type Flag uint8

const (
	FlagDefault Flag = iota
	FlagWarning
	FlagSevere
)

type Result struct {
}

type Schema struct {
	ctx      *xpath.Context
	phases   map[string][]string
	patterns []*Pattern
}

func (s Schema) Run(node xml.Node) (*Result, error) {
	return nil, nil
}

type Pattern struct {
	Id    string
	Rules []*Rule
}

func (p *Pattern) Run(node xml.Node, ctx *xpath.Context) error {
	return nil
}

type Rule struct {
	Context    xpath.Expr
	Assertions []*Assert
}

func (r *Rule) Run(node xml.Node, ctx *xpath.Context) error {
	return nil
}

type Assert struct {
	Id string
	Flag
	Message string
	Test    xpath.Expr
}

func (a *Assert) Run(node xml.Node, ctx *xpath.Context) error {
	return nil
}

type builder struct {
	rs     *dispatch.Reader
	schema *Schema
}

func Load(r io.Reader) (*Schema, error) {
	b := builder{
		rs:     dispatch.New(),
		schema: new(Schema),
	}
	b.schema.ctx = xpath.NewContext()
	b.schema.phases = make(map[string][]string)
	b.registerListener()
	return b.schema, b.load(r)
}

func (b *builder) load(r io.Reader) error {
	return b.rs.Read(r)
}

func (b *builder) registerListener() {
	b.rs.SetDefaultNamespace("http://purl.oclc.org/dsdl/schematron")
	b.rs.OnOpenPath("/schema/ns", b.onNamespace)
	b.rs.OnOpenPath("/schema/phase", b.onPhase)
	b.rs.OnOpenPath("/schema/pattern", b.onBeginPattern)
	b.rs.OnClosePath("/schema/pattern", b.onEndPattern)
}

func (b *builder) onNamespace(_ *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	prefix, err := el.GetAttribute("prefix")
	if err != nil {
		return dispatch.Done, err
	}
	uri, err := el.GetAttribute("uri")
	if err != nil {
		return dispatch.Done, err
	}
	b.schema.ctx.RegisterNS(prefix.Value, uri.Value)
	return dispatch.Ok, nil
}

func (b *builder) onPhase(_ *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}
	_ = id
	return dispatch.Ok, nil
}

func (b *builder) onBeginPattern(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}
	p := &Pattern{
		Id: id.Value,
	}
	b.schema.patterns = append(b.schema.patterns, p)

	rs.Push()
	h := newRuleHandler(p)
	rs.OnOpen(xml.NewName("rule"), h.OnOpen)
	rs.OnClose(xml.NewName("rule"), h.OnClose)

	return dispatch.Ok, nil
}

func (b *builder) onEndPattern(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	rs.Pop()
	return dispatch.Ok, nil
}

type ruleHandler struct {
	pattern *Pattern
}

func newRuleHandler(p *Pattern) *ruleHandler {
	return &ruleHandler{
		pattern: p,
	}
}

func (h *ruleHandler) OnOpen(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	context, err := el.GetAttribute("context")
	if err != nil {
		return dispatch.Done, err
	}
	expr, err := xpath.ParseString(context.Value)
	if err != nil {
		return dispatch.Done, err
	}

	r := &Rule{
		Context: expr,
	}
	h.pattern.Rules = append(h.pattern.Rules, r)
	rs.Push()

	rh := newAssertHandler(r)
	rs.OnOpen(xml.NewName("assert"), rh.OnAssert)
	rs.OnText(rh.OnText)
	return dispatch.Ok, nil
}

func (h *ruleHandler) OnClose(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	rs.Pop()
	return dispatch.Ok, nil
}

type assertHandler struct {
	rule *Rule
}

func newAssertHandler(r *Rule) *assertHandler {
	return &assertHandler{
		rule: r,
	}
}

func (h *assertHandler) OnAssert(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}

	flag, err := el.GetAttribute("flag")
	if err == nil {
		_ = flag
	}

	test, err := el.GetAttribute("test")
	if err != nil {
		return dispatch.Done, err
	}
	expr, err := xpath.ParseString(test.Value)
	if err != nil {
		return dispatch.Done, err
	}

	a := &Assert{
		Id:   id.Value,
		Test: expr,
	}
	h.rule.Assertions = append(h.rule.Assertions, a)

	return dispatch.Ok, nil
}

func (h *assertHandler) OnText(rs *dispatch.Reader, ps dispatch.Path, txt xml.Text) (dispatch.Result, error) {
	n := len(h.rule.Assertions)
	if n >= 1 && txt.Content() != "" {
		a := h.rule.Assertions[n-1]
		a.Message = txt.Content()
		h.rule.Assertions[n-1] = a
	}
	return dispatch.Ok, nil
}
