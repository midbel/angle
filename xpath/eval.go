package xpath

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"

	"github.com/midbel/angle/xml"
)

var (
	ErrComparable = errors.New("values are not comparable")
	ErrEval       = errors.New("expression can not be evaluated")
	ErrAtomic     = errors.New("atomic value")
	ErrConvert    = errors.New("value can not be converted")
)

type Chain struct {
	seq Sequence
	ctx *Context
}

func NewChain(doc xml.Node) *Chain {
	return createChain(Singleton(doc), DefaultContext())
}

func createChain(seq Sequence, ctx *Context) *Chain {
	return &Chain{
		seq: seq,
		ctx: ctx,
	}
}

func (c *Chain) Exec(expr Expr) (*Chain, error) {
	var tmp Sequence
	for i := range c.seq {
		res, err := eval(expr, createFocus(c.seq[i], 1, 1), c.ctx)
		if err != nil {
			return nil, err
		}
		tmp = append(tmp, res...)
	}
	return createChain(tmp, c.ctx.Clone()), nil
}

func (c *Chain) ExecFrom(query string) (*Chain, error) {
	expr, err := ParseString(query)
	if err != nil {
		return nil, err
	}
	return c.Exec(expr)
}

func (c *Chain) Result() Sequence {
	return c.seq
}

func (c *Chain) RegisterVar(ident string, value any) {
	c.ctx.RegisterVar(ident, value)
}

func (c *Chain) UnregisterVar(ident string) {
	c.ctx.UnregisterVar(ident)
}

func (c *Chain) RegisterNS(ident, value string) {
	c.ctx.RegisterNS(ident, value)
}

func (c *Chain) UnregisterNS(ident string) {
	c.ctx.UnregisterNS(ident)
}

func compareError(left, right any) error {
	return fmt.Errorf("%w: %v, %v", ErrComparable, left, right)
}

func ExecFrom(query string, doc xml.Node, ctx *Context) (Sequence, error) {
	p := NewParser(strings.NewReader(query))
	expr, err := p.Parse()
	if err != nil {
		return nil, err
	}
	return Exec(expr, doc, ctx)
}

func Exec(expr Expr, doc xml.Node, ctx *Context) (Sequence, error) {
	return exec(expr, doc, ctx)
}

func exec(expr Expr, node xml.Node, ctx *Context) (Sequence, error) {
	var next func(Expr, Focus, *Context) (Sequence, error)
	switch expr.(type) {
	case list:
		next = execList
	case union:
		next = execUnion
	case intersect:
		next = execIntersect
	case except:
		next = execExcept
	default:
		next = eval
		if !isAbsolute(expr) {
			n, err := rootOrNode(node)
			if err != nil {
				return nil, err
			}
			node = n
			expr = createPath(current{}, expr)
		}
	}
	it := newNodeItem(node)
	return next(expr, createFocus(it, 1, 1), ctx)
}

func isAbsolute(expr Expr) bool {
	p, ok := expr.(path)
	if !ok {
		return false
	}
	_, ok = p.Curr.(root)
	return ok
}

func rootOrNode(node xml.Node) (xml.Node, error) {
	doc, ok := node.(*xml.Document)
	if !ok {
		return node, nil
	}
	return doc.Root()
}

func execList(expr Expr, curr Focus, ctx *Context) (Sequence, error) {
	var seq Sequence
	for _, e := range expr.(list) {
		n := curr.Item.Node()
		if n == nil {
			continue
		}
		res, err := exec(e, n, ctx)
		if err != nil {
			return nil, err
		}
		seq = append(seq, res...)
	}
	return seq, nil
}

func execUnion(expr Expr, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := exec(expr.(union).Left, curr.Item.Node(), ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := exec(expr.(union).Right, curr.Item.Node(), ctx)
	if err != nil {
		return nil, err
	}
	return clearDuplicates(append(seq1, seq2...)), nil
}

func execIntersect(expr Expr, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := exec(expr.(intersect).Left, curr.Item.Node(), ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := exec(expr.(intersect).Right, curr.Item.Node(), ctx)
	if err != nil {
		return nil, err
	}

	seq, err := intersectNodes(seq1, seq2)
	if err != nil {
		return nil, err
	}
	return clearDuplicates(seq), nil
}

func execExcept(expr Expr, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := exec(expr.(except).Left, curr.Item.Node(), ctx)
	if err != nil {
		return nil, err
	}
	if err := checkAtomics(seq1); err != nil {
		return nil, err
	}
	seq2, err := exec(expr.(except).Right, curr.Item.Node(), ctx)
	if err != nil {
		return nil, err
	}

	if err := checkAtomics(seq2); err != nil {
		return nil, err
	}
	seq, err := exceptNodes(seq1, seq2)
	if err != nil {
		return nil, err
	}
	return clearDuplicates(seq), nil
}

func eval(expr Expr, curr Focus, ctx *Context) (Sequence, error) {
	var (
		seq Sequence
		err error
	)
	switch e := expr.(type) {
	case path:
		seq, err = evalPath(e, curr, ctx)
	case union:
		seq, err = evalUnion(e, curr, ctx)
	case intersect:
		seq, err = evalIntersect(e, curr, ctx)
	case except:
		seq, err = evalExcept(e, curr, ctx)
	case some:
		seq, err = evalSome(e, curr, ctx)
	case every:
		seq, err = evalEvery(e, curr, ctx)
	case let:
		seq, err = evalLet(e, curr, ctx)
	case loop:
		seq, err = evalLoop(e, curr, ctx)
	case conditional:
		seq, err = evalCondition(e, curr, ctx)
	case list:
		seq, err = evalList(e, curr, ctx)
	case root:
		seq, err = evalRoot(e, curr, ctx)
	case current:
		seq, err = evalCurrent(e, curr, ctx)
	case step:
		seq, err = evalStep(e, curr, ctx)
	case nameTest:
		seq, err = evalName(e, curr, ctx)
	case predicate:
		seq, err = evalPredicate(e, curr, ctx)
	case typeTest:
		seq, err = evalType(e, curr, ctx)
	case binary:
		seq, err = evalBinary(e, curr, ctx)
	case unary:
		seq, err = evalUnary(e, curr, ctx)
	case number:
		seq, err = evalNumber(e, curr, ctx)
	case literal:
		seq, err = evalLiteral(e, curr, ctx)
	case variable:
		seq, err = evalVariable(e, curr, ctx)
	case call:
		seq, err = evalCall(e, curr, ctx)
	default:
		return nil, ErrEval
	}
	return seq, err
}

func clearDuplicates(seq Sequence) Sequence {
	if seq.Len() <= 1 {
		return seq
	}
	var (
		tmp  Sequence
		seen = make(map[xml.Node]struct{})
	)
	for i := range seq {
		if !seq[i].Atomic() {
			_, ok := seen[seq[i].Node()]
			if ok {
				continue
			}
			seen[seq[i].Node()] = struct{}{}
		}
		tmp = append(tmp, seq[i])
	}
	return tmp
}

func evalList(expr list, curr Focus, ctx *Context) (Sequence, error) {
	var seq Sequence
	for i := range expr {
		res, err := eval(expr[i], curr, ctx)
		if err != nil {
			return nil, err
		}
		seq = append(seq, res...)
	}
	return seq, nil
}

func evalUnion(expr union, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := eval(expr.Left, curr, ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := eval(expr.Right, curr, ctx)
	if err != nil {
		return nil, err
	}
	return clearDuplicates(append(seq1, seq2...)), nil
}

func evalExcept(expr except, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := eval(expr.Left, curr, ctx)
	if err != nil {
		return nil, err
	}
	if err := checkAtomics(seq1); err != nil {
		return nil, err
	}
	seq2, err := eval(expr.Right, curr, ctx)
	if err != nil {
		return nil, err
	}

	if err := checkAtomics(seq2); err != nil {
		return nil, err
	}
	seq, err := exceptNodes(seq1, seq2)
	if err != nil {
		return nil, err
	}
	return clearDuplicates(seq), nil
}

func evalIntersect(expr intersect, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := eval(expr.Left, curr, ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := eval(expr.Right, curr, ctx)
	if err != nil {
		return nil, err
	}

	seq, err := intersectNodes(seq1, seq2)
	if err != nil {
		return nil, err
	}
	return clearDuplicates(seq), nil
}

func evalSome(expr some, curr Focus, ctx *Context) (Sequence, error) {
	clone := ctx.Clone()
	for err := range combine(expr.Values, curr, clone) {
		if err != nil {
			return nil, err
		}
		res, err := eval(expr.Body, curr, clone)
		if err != nil {
			return nil, err
		}
		ok, err := effectiveBooleanValue(res)
		if err != nil {
			return nil, err
		}
		if ok {
			return Singleton(true), nil
		}
	}
	return Singleton(false), nil
}

func evalEvery(expr every, curr Focus, ctx *Context) (Sequence, error) {
	clone := ctx.Clone()
	for err := range combine(expr.Values, curr, clone) {
		if err != nil {
			return nil, err
		}
		res, err := eval(expr.Body, curr, clone)
		if err != nil {
			return nil, err
		}
		ok, err := effectiveBooleanValue(res)
		if err != nil {
			return nil, err
		}
		if !ok {
			return Singleton(false), nil
		}
	}
	return Singleton(true), nil
}

func evalLoop(expr loop, curr Focus, ctx *Context) (Sequence, error) {
	var (
		clone = ctx.Clone()
		res   Sequence
	)
	for err := range combine(expr.Values, curr, clone) {
		if err != nil {
			return nil, err
		}
		tmp, err := eval(expr.Body, curr, clone)
		if err != nil {
			return nil, err
		}
		res = append(res, tmp...)
	}
	return res, nil
}

func evalCondition(expr conditional, curr Focus, ctx *Context) (Sequence, error) {
	seq, err := eval(expr.Test, curr, ctx)
	if err != nil {
		return nil, err
	}
	ok, err := effectiveBooleanValue(seq)
	if err != nil {
		return nil, err
	}
	if ok {
		return eval(expr.Csq, curr, ctx)
	}
	return eval(expr.Alt, curr, ctx)
}

func evalLet(expr let, curr Focus, ctx *Context) (Sequence, error) {
	var (
		clone   = ctx.Clone()
		binding = expr.Values[0]
	)
	seq, err := eval(binding.Expr, curr, clone)
	if err != nil {
		return nil, err
	}
	clone.RegisterVar(binding.Ident, seq)
	if len(expr.Values) == 1 {
		return eval(expr.Body, curr, clone)
	} else {
		n := let{
			Values: expr.Values[1:],
			Body:   expr.Body,
		}
		return eval(n, curr, clone)
	}
}

func evalCall(expr call, curr Focus, ctx *Context) (Sequence, error) {
	uri, err := ctx.ResolveFunctionNamespace(expr.Name.Prefix)
	if err != nil {
		return nil, err
	}
	qn := qname{
		Uri:  uri,
		Name: expr.Name.Name,
	}
	fn, ok := builtins[qn]
	if !ok {
		return nil, fmt.Errorf("%s: undefined builtin function", expr.Name.Name)
	}
	args := make([]Sequence, 0, len(expr.Args))
	for i := range expr.Args {
		res, err := eval(expr.Args[i], curr, ctx)
		if err != nil {
			return nil, err
		}
		args = append(args, res)
	}
	if fn.UseCtxItem && len(args) == 0 {
		if curr.Item == nil {
			return nil, ErrContext
		}
		args = append(args, Singleton(curr.Item))
	}
	if fn.MinArgs >= 0 && len(args) < fn.MinArgs {
		return nil, ErrArgument
	}
	if fn.MaxArgs >= 0 && len(args) > fn.MaxArgs {
		return nil, ErrArgument
	}
	res, err := fn.Func(ctx, curr, args)
	if err != nil {
		err = fmt.Errorf("%s: %w", qn.Name, err)
	}
	return res, err
}

func evalPath(expr path, curr Focus, ctx *Context) (Sequence, error) {
	seq, err := eval(expr.Curr, curr, ctx)
	if err != nil {
		return nil, err
	}
	var res Sequence
	for i := range seq {
		tmp, err := eval(expr.Next, curr.Sub(seq[i], seq.Len(), i+1), ctx)
		if err != nil {
			return nil, err
		}
		res = append(res, tmp...)
	}
	return clearDuplicates(res), nil
}

func evalRoot(_ root, curr Focus, ctx *Context) (Sequence, error) {
	node, err := currentNode(curr.Item)
	if err != nil {
		return nil, err
	}
	n := traverseRoot(node)
	if n == nil {
		return nil, nil
	}
	return Singleton(n), nil
}

func evalCurrent(_ current, curr Focus, ctx *Context) (Sequence, error) {
	return Singleton(curr.Item), nil
}

func evalStep(expr step, curr Focus, ctx *Context) (Sequence, error) {
	switch expr.axis {
	default:
		return nil, fmt.Errorf("unsupported axis")
	case SelfAxis:
		if curr.Item.Atomic() {
			return nil, fmt.Errorf("%w not allowed with axis", ErrAtomic)
		}
		return eval(expr.Expr, curr.Sub(curr.Item, 1, 1), ctx)
	case AttributeAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		attrs := traverseAttributes(node)
		return createSequenceFromNodes(attrs, expr.Expr, curr, ctx)
	case ParentAxis:
		n, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		if p := n.Parent(); p != nil {
			it := newNodeItem(p)
			return eval(expr.Expr, curr.Sub(it, 1, 1), ctx)
		}
	case ChildAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		nodes := traverseChild(node)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	case DescendantAxis, DescendantOrSelfAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		traverse := traverseDeep
		if expr.axis == DescendantOrSelfAxis {
			traverse = traverseDeepAndSelf
		}
		nodes := traverse(node, 0)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	case AncestorAxis, AncestorOrSelfAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		nodes := traverseAncestors(node, expr.axis == AncestorOrSelfAxis)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	case FollowingAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		nodes := traverseFollowing(node)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	case FollowingSiblingAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		nodes := traverseFollowingSiblings(node)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	case PrecedingAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		nodes := traversePreceding(node)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	case PrecedingSiblingAxis:
		node, err := currentNode(curr.Item)
		if err != nil {
			return nil, err
		}
		nodes := traversePrecedingSiblings(node)
		return createSequenceFromNodes(nodes, expr.Expr, curr, ctx)
	}
	return nil, nil
}

func evalName(expr nameTest, curr Focus, ctx *Context) (Sequence, error) {
	node, err := currentNode(curr.Item)
	if err != nil {
		return nil, err
	}
	n, ok := getNameFromNode(node)
	if !ok {
		return nil, nil
	}
	if node.Type() == xml.AttrNode && n.URI != "" {
		return nil, nil
	}
	switch {
	case expr.Prefix == "*":
	case expr.Prefix != "":
		uri, err := ctx.ResolveElementNamespace(expr.Prefix)
		if err != nil {
			return nil, err
		}
		if n.URI != uri {
			return nil, nil
		}
	default:
		uri := ctx.DefaultElementNamespace()
		if n.URI != uri {
			return nil, nil
		}
	}
	if expr.Name != "" && expr.Name != "*" && expr.Name != n.Local {
		return nil, nil
	}
	return Singleton(node), nil
}

func evalType(expr typeTest, curr Focus, ctx *Context) (Sequence, error) {
	var nt xml.NodeType
	switch expr.Kind {
	case NodeTypeNode:
		if curr.Item.Atomic() {
			return nil, ErrAtomic
		}
		return Singleton(curr.Item), nil
	case NodeTypeElem:
		nt = xml.ElementNode
	case NodeTypeAttr:
		nt = xml.AttrNode
	case NodeTypeText:
		nt = xml.TextNode
	case NodeTypeComment:
		nt = xml.CommentNode
	case NodeTypePI:
		nt = xml.PINode
	default:
		return nil, nil
	}
	node, err := currentNode(curr.Item)
	if err != nil {
		return nil, err
	}
	if t := node.Type(); t != nt {
		return nil, nil
	}
	return Singleton(node), nil
}

func evalPredicate(expr predicate, curr Focus, ctx *Context) (Sequence, error) {
	seq, err := eval(expr.Expr, curr, ctx)
	if err != nil {
		return nil, err
	}
	var res Sequence
	for i := range seq {
		sub, err := eval(expr.Check, curr.Sub(seq[i], seq.Len(), i+1), ctx)
		if err != nil {
			return nil, err
		}
		ok, err := isMatch(sub, i+1)
		if err != nil {
			return nil, err
		}
		if ok {
			res = append(res, seq[i])
		}
	}
	return res, nil
}

func evalBinary(expr binary, curr Focus, ctx *Context) (Sequence, error) {
	switch expr.op {
	case Add, Sub, Mul, Div, Mod:
		return evalArithmetic(expr, curr, ctx)
	case Concat:
		return evalConcat(expr, curr, ctx)
	case Eq, Ne, Lt, Le, Gt, Ge, ValEq, ValNe, ValLt, ValLe, ValGe, ValGt:
		return evalCompare(expr, curr, ctx)
	case And:
		return evalAnd(expr, curr, ctx)
	case Or:
		return evalOr(expr, curr, ctx)
	default:
		return nil, fmt.Errorf("unsupported binary operator")
	}
}

func evalArithmetic(expr binary, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := eval(expr.left, curr, ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := eval(expr.right, curr, ctx)
	if err != nil {
		return nil, err
	}
	switch expr.op {
	case Add:
		return doAdd(seq1, seq2)
	case Sub:
		return doSub(seq1, seq2)
	case Mul:
		return doMul(seq1, seq2)
	case Div:
		return doDiv(seq1, seq2)
	case Mod:
		return doMod(seq1, seq2)
	default:
		return nil, fmt.Errorf("unsupported arithmetic operator")
	}
}

func evalConcat(expr binary, curr Focus, ctx *Context) (Sequence, error) {
	seq1, err := eval(expr.left, curr, ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := eval(expr.right, curr, ctx)
	if err != nil {
		return nil, err
	}

	if seq1.Len() > 1 || seq2.Len() > 1 {
		return nil, fmt.Errorf("sequences too long")
	}
	var left string
	if !seq1.Empty() {
		left, err = stringify(seq1[0].Value())
		if err != nil {
			return nil, err
		}
	}
	var right string
	if !seq2.Empty() {
		right, err = stringify(seq2[0].Value())
		if err != nil {
			return nil, err
		}
	}
	return Singleton(left + right), nil
}

func evalAnd(expr binary, curr Focus, ctx *Context) (Sequence, error) {
	left, err := eval(expr.left, curr, ctx)
	if err != nil {
		return nil, err
	}
	ok, err := effectiveBooleanValue(left)
	if err != nil || !ok {
		return Singleton(false), err
	}
	right, err := eval(expr.right, curr, ctx)
	if err != nil {
		return nil, err
	}
	ok, err = effectiveBooleanValue(right)
	if err != nil || !ok {
		return Singleton(false), err
	}
	return Singleton(true), nil
}

func evalOr(expr binary, curr Focus, ctx *Context) (Sequence, error) {
	left, err := eval(expr.left, curr, ctx)
	if err != nil {
		return nil, err
	}
	ok, err := effectiveBooleanValue(left)
	if err != nil || ok {
		return Singleton(true), err
	}
	right, err := eval(expr.right, curr, ctx)
	if err != nil {
		return nil, err
	}
	ok, err = effectiveBooleanValue(right)
	if err != nil || ok {
		return Singleton(true), err
	}
	return Singleton(false), nil
}

func evalCompare(expr binary, curr Focus, ctx *Context) (Sequence, error) {
	var (
		value any
		err   error
	)
	seq1, err := eval(expr.left, curr, ctx)
	if err != nil {
		return nil, err
	}
	seq2, err := eval(expr.right, curr, ctx)
	if err != nil {
		return nil, err
	}
	switch expr.op {
	case ValEq:
		return valEq(seq1, seq2)
	case ValNe:
		return valNe(seq1, seq2)
	case ValLt:
		return valLt(seq1, seq2)
	case ValLe:
		return valLe(seq1, seq2)
	case ValGt:
		return valGt(seq1, seq2)
	case ValGe:
		return valGe(seq1, seq2)
	case Eq:
		value, err = isEq(seq1, seq2)
	case Ne:
		value, err = isNe(seq1, seq2)
	case Lt:
		value, err = isLt(seq1, seq2)
	case Le:
		value, err = isLe(seq1, seq2)
	case Gt:
		value, err = isGt(seq1, seq2)
	case Ge:
		value, err = isGe(seq1, seq2)
	case Before:
	case After:
	default:
		err = fmt.Errorf("unsupported comparison operator")
	}
	if err != nil {
		return nil, err
	}
	return Singleton(value), nil
}

func evalUnary(expr unary, curr Focus, ctx *Context) (Sequence, error) {
	seq, err := eval(expr.right, curr, ctx)
	if err != nil {
		return nil, err
	}
	switch expr.op {
	case Sub:
		if seq.Len() != 1 {
			return nil, fmt.Errorf("singleton sequence expected")
		}
		val, err := atomize(seq[0].Value())
		if err != nil {
			return nil, err
		}
		f, err := castToFloat(val)
		if err != nil {
			return nil, err
		}
		return Singleton(-f), nil
	default:
		return nil, fmt.Errorf("unsupported unary operator")
	}
	return nil, nil
}

func evalNumber(expr number, curr Focus, ctx *Context) (Sequence, error) {
	return Singleton(expr.value), nil
}

func evalLiteral(expr literal, curr Focus, ctx *Context) (Sequence, error) {
	return Singleton(expr.str), nil
}

func evalVariable(expr variable, curr Focus, ctx *Context) (Sequence, error) {
	v, err := ctx.ResolveVar(expr.ident)
	if err != nil {
		return nil, err
	}
	if v, ok := v.(Sequence); ok {
		return v, nil
	}
	return Singleton(v), nil
}

func equal(left, right any) (bool, error) {
	return left == right, nil
}

func notEqual(left, right any) (bool, error) {
	return left != right, nil
}

func greaterThan(left, right any) (bool, error) {
	switch e := left.(type) {
	case int64:
		r, ok := right.(int64)
		if !ok {
			return false, compareError(left, right)
		}
		return e > r, nil
	case float64:
		r, ok := right.(float64)
		if !ok {
			return false, compareError(left, right)
		}
		return e > r, nil
	case string:
		r, ok := right.(string)
		if !ok {
			return false, compareError(left, right)
		}
		return e > r, nil
	default:
		return false, compareError(left, right)
	}
}

func greaterEq(left, right any) (bool, error) {
	switch e := left.(type) {
	case int64:
		r, ok := right.(int64)
		if !ok {
			return false, compareError(left, right)
		}
		return e >= r, nil
	case float64:
		r, ok := right.(float64)
		if !ok {
			return false, compareError(left, right)
		}
		return e >= r, nil
	case string:
		r, ok := right.(string)
		if !ok {
			return false, compareError(left, right)
		}
		return e >= r, nil
	default:
		return false, compareError(left, right)
	}
}

func lesserThan(left, right any) (bool, error) {
	switch e := left.(type) {
	case int64:
		r, ok := right.(int64)
		if !ok {
			return false, compareError(left, right)
		}
		return e < r, nil
	case float64:
		r, ok := right.(float64)
		if !ok {
			return false, compareError(left, right)
		}
		return e < r, nil
	case string:
		r, ok := right.(string)
		if !ok {
			return false, compareError(left, right)
		}
		return e < r, nil
	default:
		return false, compareError(left, right)
	}
}

func lesserEq(left, right any) (bool, error) {
	switch e := left.(type) {
	case int64:
		r, ok := right.(int64)
		if !ok {
			return false, compareError(left, right)
		}
		return e <= r, nil
	case float64:
		r, ok := right.(float64)
		if !ok {
			return false, compareError(left, right)
		}
		return e <= r, nil
	case string:
		r, ok := right.(string)
		if !ok {
			return false, compareError(left, right)
		}
		return e <= r, nil
	default:
		return false, compareError(left, right)
	}
}

func isEq(left, right Sequence) (bool, error) {
	return compare(left, right, equal)
}

func valEq(left, right Sequence) (Sequence, error) {
	return compareValue(left, right, equal)
}

func isNe(left, right Sequence) (bool, error) {
	return compare(left, right, notEqual)
}

func valNe(left, right Sequence) (Sequence, error) {
	return compareValue(left, right, notEqual)
}

func isGt(left, right Sequence) (bool, error) {
	return compare(left, right, greaterThan)
}

func valGt(left, right Sequence) (Sequence, error) {
	return compareValue(left, right, greaterThan)
}

func isGe(left, right Sequence) (bool, error) {
	return compare(left, right, greaterEq)
}

func valGe(left, right Sequence) (Sequence, error) {
	return compareValue(left, right, greaterEq)
}

func isLt(left, right Sequence) (bool, error) {
	return compare(left, right, lesserThan)
}

func valLt(left, right Sequence) (Sequence, error) {
	return compareValue(left, right, lesserThan)
}

func isLe(left, right Sequence) (bool, error) {
	return compare(left, right, lesserEq)
}

func valLe(left, right Sequence) (Sequence, error) {
	return compareValue(left, right, lesserEq)
}

func compareValue(left, right Sequence, cmp func(left, right any) (bool, error)) (Sequence, error) {
	if left.Empty() || right.Empty() {
		return left, nil
	}
	if left.Len() > 1 || right.Len() > 1 {
		return nil, ErrSingleton
	}
	e, r, err := convertTo(left[0], right[0])
	if err != nil {
		return nil, err
	}
	ok, err := cmp(e, r)
	if err != nil {
		return nil, err
	}
	return Singleton(ok), nil
}

func compare(left, right Sequence, cmp func(left, right any) (bool, error)) (bool, error) {
	if left.Empty() || right.Empty() {
		return false, nil
	}
	for i := range left {
		for j := range right {
			e, r, err := convertTo(left[i], right[j])
			if err != nil {
				return false, err
			}
			ok, err := cmp(e, r)
			if ok || err != nil {
				return ok, err
			}
		}
	}
	return false, nil
}

func doAdd(left, right Sequence) (Sequence, error) {
	return compute(left, right, func(left, right float64) (float64, error) {
		return left + right, nil
	})
}

func doSub(left, right Sequence) (Sequence, error) {
	return compute(left, right, func(left, right float64) (float64, error) {
		return left - right, nil
	})
}

func doMul(left, right Sequence) (Sequence, error) {
	return compute(left, right, func(left, right float64) (float64, error) {
		return left * right, nil
	})
}

func doDiv(left, right Sequence) (Sequence, error) {
	return compute(left, right, func(left, right float64) (float64, error) {
		if right == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return left / right, nil
	})
}

func doMod(left, right Sequence) (Sequence, error) {
	return compute(left, right, func(left, right float64) (float64, error) {
		if right == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return math.Mod(left, right), nil
	})
}

func compute(left, right Sequence, do func(left, right float64) (float64, error)) (Sequence, error) {
	if left.Empty() || right.Empty() {
		return nil, nil
	}
	if left.Len() != 1 || right.Len() != 1 {
		return nil, ErrSingleton
	}
	e, r, err := convertTo(left[0], right[0])
	if err != nil {
		return nil, err
	}
	if !isNumeric(e) || !isNumeric(r) {
		return nil, ErrType
	}
	e, r, err = promoteTo(e, r)
	if err != nil {
		return nil, err
	}
	x, err := doCompute(e, r, do)
	if err != nil {
		return nil, err
	}
	return Singleton(x), nil
}

func doCompute(left, right any, do func(left, right float64) (float64, error)) (any, error) {
	conv := func(v any) (float64, bool, error) {
		switch x := v.(type) {
		case int64:
			return float64(x), true, nil
		case float64:
			return x, false, nil
		default:
			return 0, false, ErrType
		}

	}
	v1, ok1, err := conv(left)
	if err != nil {
		return 0, err
	}
	v2, ok2, err := conv(right)
	if err != nil {
		return 0, err
	}
	x, err := do(v1, v2)
	if err != nil {
		return nil, err
	}
	if ok1 && ok2 {
		return int64(x), nil
	}
	return x, nil
}

func isMatch(seq Sequence, index int) (bool, error) {
	if seq.Singleton() && seq[0].Atomic() {
		switch n := seq[0].Value().(type) {
		case int64:
			return int(n) == index, nil
		case float64:
			return int(n) == index, nil
		default:
		}
	}
	return effectiveBooleanValue(seq)
}

func effectiveBooleanValue(seq Sequence) (bool, error) {
	if seq.Empty() {
		return false, nil
	}

	if seq[0].Atomic() {
		if seq.Len() != 1 {
			return false, fmt.Errorf("ebv is undefined for a sequence of multiple atomic values")
		}

		switch x := seq[0].Value().(type) {
		case string:
			return x != "", nil
		case int64:
			return x != 0, nil
		case float64:
			return x != 0 && !math.IsNaN(x), nil
		case bool:
			return x, nil
		default:
			return false, fmt.Errorf("unsupported atomic type %T", x)
		}
	}

	for i := range seq {
		if seq[i].Atomic() {
			return false, fmt.Errorf("ebv is undefined for a mixed sequence")
		}
	}
	return true, nil
}

func currentNode(item Item) (xml.Node, error) {
	if item.Atomic() {
		return nil, fmt.Errorf("node item expected")
	}
	return item.Node(), nil
}

func createSequenceFromNodes(nodes []xml.Node, expr Expr, curr Focus, ctx *Context) (Sequence, error) {
	var seq Sequence
	for i := range nodes {
		it := newNodeItem(nodes[i])
		res, err := eval(expr, curr.Sub(it, len(nodes), i+1), ctx)
		if err != nil {
			return nil, err
		}
		seq = append(seq, res...)
	}
	return seq, nil
}

func traverseAttributes(node xml.Node) []xml.Node {
	el, ok := node.(*xml.Element)
	if !ok {
		return nil
	}
	nodes := make([]xml.Node, 0, len(el.Attributes))
	for i := range el.Attributes {
		nodes = append(nodes, el.Attributes[i])
	}
	return nodes
}

func traversePreceding(node xml.Node) []xml.Node {
	var (
		list   = traversePrecedingSiblings(node)
		result []xml.Node
	)

	for i := range list {
		res := traverseDeepAndSelf(list[i], 0)
		result = append(result, res...)
	}
	if parent := node.Parent(); parent != nil {
		res := traversePreceding(parent)
		result = append(result, res...)
	}
	return result
}

func traversePrecedingSiblings(node xml.Node) []xml.Node {
	parent := node.Parent()
	if parent == nil {
		return nil
	}
	var children []xml.Node
	switch n := parent.(type) {
	case *xml.Document:
		children = n.Children
	case *xml.Element:
		children = n.Children
	default:
		return nil
	}
	res := slices.Clone(children[:node.Position()])
	slices.Reverse(res)
	return res
}

func traverseFollowing(node xml.Node) []xml.Node {
	var (
		list   = traverseFollowingSiblings(node)
		result []xml.Node
	)
	for i := range list {
		res := traverseDeepAndSelf(list[i], 0)
		result = append(result, res...)
	}
	if parent := node.Parent(); parent != nil {
		res := traverseFollowing(parent)
		result = append(result, res...)
	}
	return result
}

func traverseFollowingSiblings(node xml.Node) []xml.Node {
	parent := node.Parent()
	if parent == nil {
		return nil
	}
	var children []xml.Node
	switch n := parent.(type) {
	case *xml.Document:
		children = n.Children
	case *xml.Element:
		children = n.Children
	default:
		return nil
	}
	return children[node.Position()+1:]
}

func traverseAncestors(node xml.Node, self bool) []xml.Node {
	var list []xml.Node
	if self {
		list = append(list, node)
	}
	for {
		tmp := node.Parent()
		if tmp == nil {
			break
		}
		list = append(list, tmp)
		node = tmp
	}
	return list
}

func traverseRoot(node xml.Node) xml.Node {
	root := node
	for {
		tmp := root.Parent()
		if tmp == nil {
			break
		}
		root = tmp
	}
	return root
}

func traverseDeepAndSelf(node xml.Node, depth int) []xml.Node {
	nodes := []xml.Node{node}
	others := traverseDeep(node, depth)
	return append(nodes, others...)
}

func traverseDeep(node xml.Node, depth int) []xml.Node {
	var nodes []xml.Node

	var walk func(xml.Node)
	walk = func(n xml.Node) {
		for _, child := range traverseChild(n) {
			nodes = append(nodes, child)
			walk(child)
		}
	}

	walk(node)
	return nodes
}

func traverseChild(node xml.Node) []xml.Node {
	switch n := node.(type) {
	case *xml.Document:
		return n.Children
	case *xml.Element:
		return n.Children
	default:
		return nil
	}
}

func getNameFromNode(node xml.Node) (xml.Name, bool) {
	switch n := node.(type) {
	case *xml.Element:
		return n.Name, true
	case *xml.PI:
		return n.Name, true
	case *xml.Attribute:
		return n.Name, true
	default:
		return xml.Name{}, false
	}
}

func exceptNodes(left, right Sequence) (Sequence, error) {
	if err := checkAtomics(right); err != nil {
		return nil, err
	}
	var tmp Sequence
	for j := range left {
		if left[j].Atomic() {
			return nil, fmt.Errorf("%w not allowed", ErrAtomic)
		}
		ok := slices.ContainsFunc(right, func(it Item) bool {
			return it.Node() == left[j].Node()
		})
		if !ok {
			tmp = append(tmp, left[j])
		}
	}
	return tmp, nil
}

func intersectNodes(left, right Sequence) (Sequence, error) {
	if err := checkAtomics(right); err != nil {
		return nil, err
	}
	var tmp Sequence
	for j := range left {
		if left[j].Atomic() {
			return nil, fmt.Errorf("%w not allowed", ErrAtomic)
		}
		ok := slices.ContainsFunc(right, func(it Item) bool {
			return it.Node() == left[j].Node()
		})
		if !ok {
			continue
		}
		tmp = append(tmp, left[j])
	}
	return tmp, nil
}

func checkAtomics(seq Sequence) error {
	for _, item := range seq {
		if item.Atomic() {
			return fmt.Errorf("%w not allowed", ErrAtomic)
		}
	}
	return nil
}

func combine(all []assign, curr Focus, ctx *Context) iter.Seq[error] {
	it := func(yield func(error) bool) {
		if len(all) == 0 {
			return
		}
		seq, err := eval(all[0].Expr, curr, ctx)
		if err != nil {
			yield(err)
			return
		}
		for i := range seq {
			ctx.RegisterVar(all[0].Ident, seq[i])
			if len(all) == 1 {
				if ok := yield(nil); !ok {
					return
				}
				continue
			}

			for err := range combine(all[1:], curr, ctx) {
				if ok := yield(err); !ok {
					return
				}
			}
		}
		ctx.UnregisterVar(all[0].Ident)
	}
	return it
}
