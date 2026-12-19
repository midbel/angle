package sch

import (
	"fmt"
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
	b.rs.OnOpenPath("/schema/pattern", b.onPattern)
	b.rs.OnOpenPath("/schema/pattern/rule", b.onRule)
	b.rs.OnOpenPath("/schema/pattern/rule/assert", b.onAssert)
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

func (b *builder) onPattern(_ *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	fmt.Println("builder.pattern", el.Name, ps)
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}
	_ = id
	return dispatch.Ok, nil
}

func (b *builder) onRule(_ *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	fmt.Println("builder.rule", el.Name, ps)
	context, err := el.GetAttribute("context")
	if err != nil {
		return dispatch.Done, err
	}
	expr, err := xpath.ParseString(context.Value)
	if err != nil {
		return dispatch.Done, err
	}
	_ = expr
	return dispatch.Ok, nil
}

func (b *builder) onAssert(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	fmt.Println("builder.assert", el.Name, ps)
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}
	_ = id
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
	_ = expr
	rs.OnTextOnce(func(_ *dispatch.Reader, ps dispatch.Path, txt xml.Text) (dispatch.Result, error) {
		return dispatch.Done, nil
	})
	return dispatch.Ok, nil
}
