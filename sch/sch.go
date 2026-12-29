package sch

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/midbel/angle/dispatch"
	"github.com/midbel/angle/xml"
	"github.com/midbel/angle/xpath"
)

var ErrAssert = errors.New("assertion failed")

type Flag uint8

const (
	FlagDefault Flag = iota
	FlagWarning
	FlagSevere
)

// type Report struct {
// 	Results []Result
// }

type Result struct {
	Pattern string
	Ident   string
	Message string
	Severe  bool
	Pass    int
	Fail    int
}

func (r Result) Total() int {
	return r.Pass + r.Fail
}

func (r Result) Percentage() (float64, float64) {
	total := r.Total()
	if total == 0 {
		return 0, 0
	}
	return float64(r.Pass) / float64(total), float64(r.Fail) / float64(total)
}

const (
	All       = "#ALL"
	Default   = "#DEFAULT"
	Namespace = "http://purl.oclc.org/dsdl/schematron"
)

type Schema struct {
	ctx          *xpath.Context
	phases       map[string][]string
	defaultPhase string
	patterns     []*Pattern
}

func createSchema() *Schema {
	sh := Schema{
		ctx:    xpath.DefaultContext(),
		phases: make(map[string][]string),
	}
	return &sh
}

func (s *Schema) RegisterNS(prefix, uri string) {
	s.ctx.RegisterNS(prefix, uri)
}

func (s *Schema) Exists(id string) bool {
	ok := slices.ContainsFunc(s.patterns, func(p *Pattern) bool {
		return p.Id == id
	})
	return ok
}

func (s *Schema) RunAll(node xml.Node) ([]*Result, error) {
	return s.Run(node, All)
}

func (s *Schema) RunDefault(node xml.Node) ([]*Result, error) {
	return s.Run(node, s.defaultPhase)
}

func (s *Schema) Run(node xml.Node, phase string) ([]*Result, error) {
	patterns, err := s.collectPatternsFromPhase(phase)
	if err != nil {
		return nil, err
	}
	var res []*Result
	for _, p := range patterns {
		ix := slices.IndexFunc(s.patterns, func(pat *Pattern) bool {
			return pat.Id == p
		})
		if ix < 0 {
			return nil, fmt.Errorf("%s: no such pattern", p)
		}
		tmp, err := s.patterns[ix].Run(node, s.ctx)
		if err != nil {
			return nil, err
		}
		res = append(res, tmp...)
	}
	return res, nil
}

func (s *Schema) collectPatternsFromPhase(phase string) ([]string, error) {
	var (
		patterns []string
		ok       bool
	)
	switch phase {
	case "":
		return nil, fmt.Errorf("empty phase not allow")
	case All:
		for _, p := range s.patterns {
			patterns = append(patterns, p.Id)
		}
		// for ps := range maps.Values(s.phases) {
		// 	for i := range ps {
		// 		ok := slices.Contains(patterns, ps[i])
		// 		if ok {
		// 			continue
		// 		}
		// 		patterns = append(patterns, ps[i])
		// 	}
		// }
		ok = true
	case Default:
		if s.defaultPhase == "" {
			return nil, fmt.Errorf("no default phase defined on schema")
		}
		patterns, ok = s.phases[s.defaultPhase]
	default:
		patterns, ok = s.phases[phase]
	}
	if !ok {
		return nil, fmt.Errorf("%s: no such phase", phase)
	}
	return patterns, nil
}

func (s *Schema) registerPhase(name, pattern string) {
	if pattern == "" {
		s.phases[name] = nil
	} else {
		ok := slices.Contains(s.phases[name], pattern)
		if ok {
			return
		}
		s.phases[name] = append(s.phases[name], pattern)
	}
}

type Pattern struct {
	Id    string
	Vars  xpath.Env[xpath.Expr]
	Rules []*Rule
}

func createPattern(id string) *Pattern {
	p := &Pattern{
		Id:   id,
		Vars: make(xpath.Env[xpath.Expr]),
	}
	return p
}

func (p *Pattern) Run(node xml.Node, ctx *xpath.Context) ([]*Result, error) {
	var res []*Result

	sub := ctx.Clone()
	for id, expr := range p.Vars {
		seq, err := xpath.Exec(expr, node, ctx)
		if err != nil {
			return nil, err
		}
		sub.RegisterVar(id, seq)
	}
	for _, r := range p.Rules {
		tmp, err := r.Run(node, sub)
		if err != nil {
			return nil, err
		}
		for i := range tmp {
			tmp[i].Pattern = p.Id
		}
		res = append(res, tmp...)
	}
	return res, nil
}

type Rule struct {
	Context    xpath.Expr
	Vars       xpath.Env[xpath.Expr]
	Assertions []*Assert
}

func createRule(expr xpath.Expr) *Rule {
	r := &Rule{
		Context: expr,
		Vars:    make(xpath.Env[xpath.Expr]),
	}
	return r
}

func (r *Rule) Select(node xml.Node, ctx *xpath.Context) (xpath.Sequence, error) {
	for id, expr := range r.Vars {
		seq, err := xpath.Exec(expr, node, ctx)
		if err != nil {
			return nil, err
		}
		ctx.RegisterVar(id, seq)
	}
	return xpath.Exec(r.Context, node, ctx)
}

func (r *Rule) Run(node xml.Node, ctx *xpath.Context) ([]*Result, error) {
	sub := ctx.Clone()
	seq, err := r.Select(node, sub)
	if err != nil {
		return nil, err
	}
	var res []*Result
	for _, a := range r.Assertions {
		r := &Result{
			Ident:   a.Id,
			Message: a.Message,
		}
		if a.Flag == FlagSevere {
			r.Severe = true
		}
		for i := range seq {
			n := seq[i].Node()
			if n == nil {
				continue
			}
			_, err := a.Run(n, sub)
			switch {
			case err == nil:
				r.Pass++
			case errors.Is(err, ErrAssert):
				r.Fail++
			default:
				return nil, err
			}

		}
		res = append(res, r)
	}
	return res, nil
}

type Report struct {
	Id string
	Flag
	Message string
	Test    xpath.Expr
}

func (r *Report) Run(node xml.Node, ctx *xpath.Context) (bool, error) {
	seq, err := xpath.Exec(r.Test, node, ctx)
	if err != nil {
		return false, err
	}
	if !seq.True() {
		return true, ErrAssert
	}
	return false, nil
}

type Assert struct {
	Id string
	Flag
	Message string
	Test    xpath.Expr
}

func (a *Assert) Run(node xml.Node, ctx *xpath.Context) (bool, error) {
	seq, err := xpath.Exec(a.Test, node, ctx)
	if err != nil {
		return false, err
	}
	if !seq.True() {
		return true, ErrAssert
	}
	return true, nil
}

type builder struct {
	rs     *dispatch.Reader
	schema *Schema
}

func Load(r io.Reader) (*Schema, error) {
	b := builder{
		rs:     dispatch.New(),
		schema: createSchema(),
	}
	b.registerListener()
	return b.schema, b.load(r)
}

func (b *builder) load(r io.Reader) error {
	err := b.rs.Read(r)
	if err != nil {
		return err
	}
	if len(b.schema.phases) == 0 {
		return fmt.Errorf("no phases defined")
	}
	return nil
}

func (b *builder) registerListener() {
	b.rs.SetDefaultNamespace(Namespace)
	b.rs.OnOpenPath("/schema", b.onSchema)
	b.rs.OnOpenPath("/schema/ns", b.onNamespace)
	b.rs.OnOpenPath("/schema/let", b.onLet)
	b.rs.OnOpenPath("/schema/phase", b.onOpenPhase)
	b.rs.OnClosePath("/schema/phase", b.onClosePhase)
	b.rs.OnOpenPath("/schema/pattern", b.onBeginPattern)
	b.rs.OnClosePath("/schema/pattern", b.onEndPattern)
}

func (b *builder) onSchema(_ *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	phase, err := el.GetAttribute("defaultPhase")
	if err == nil {
		b.schema.defaultPhase = phase.Value
	}
	return dispatch.Ok, nil
}

func (b *builder) onLet(_ *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	ident, err := el.GetAttribute("name")
	if err != nil {
		return dispatch.Done, err
	}
	test, err := el.GetAttribute("value")
	if err != nil {
		return dispatch.Done, err
	}
	expr, err := xpath.ParseString(test.Value)
	if err != nil {
		return dispatch.Done, err
	}
	_, _ = ident, expr
	return dispatch.Ok, fmt.Errorf("not implemented")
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
	b.schema.RegisterNS(prefix.Value, uri.Value)
	return dispatch.Ok, nil
}

func (b *builder) onOpenPhase(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}
	b.schema.registerPhase(id.Value, "")
	rs.Push()
	rs.OnOpen(xml.NewName("active"), func(_ *dispatch.Reader, _ dispatch.Path, el xml.Element) (dispatch.Result, error) {
		pat, err := el.GetAttribute("pattern")
		if err == nil {
			b.schema.registerPhase(id.Value, pat.Value)
		}
		return dispatch.Ok, err
	})
	return dispatch.Ok, nil
}

func (b *builder) onClosePhase(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	rs.Pop()
	return dispatch.Ok, nil
}

func (b *builder) onBeginPattern(rs *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	id, err := el.GetAttribute("id")
	if err != nil {
		return dispatch.Done, err
	}
	if ok := b.schema.Exists(id.Value); ok {
		return dispatch.Done, fmt.Errorf("%s: pattern already defined", id.Value)
	}
	p := createPattern(id.Value)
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

	r := createRule(expr)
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
	t := strings.TrimSpace(txt.Content())
	if n >= 1 && t != "" {
		a := h.rule.Assertions[n-1]
		a.Message = t
		h.rule.Assertions[n-1] = a
	}
	return dispatch.Ok, nil
}
