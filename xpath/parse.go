package xpath

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Parser struct {
	scan *Scanner
	curr Token
	peek Token

	infix   map[rune]func(Expr) (Expr, error)
	postfix map[rune]func(Expr) (Expr, error)
	prefix  map[rune]func() (Expr, error)

	ends []endExprFunc
}

func ParseString(str string) (Expr, error) {
	p := NewParser(strings.NewReader(str))
	return p.Parse()
}

func NewParser(r io.Reader) *Parser {
	p := &Parser{
		scan: Scan(r),
	}
	p.prefix = map[rune]func() (Expr, error){
		Sub:      p.parseReverse,
		BegGrp:   p.parseGroup,
		Literal:  p.parseLiteral,
		Number:   p.parseNumber,
		Variable: p.parseVariable,
		Slash:    p.parseRoot,
		Deep:     p.parseDeep,
		Attr:     p.parseAttribute,
		Name:     p.parseName,
		Mul:      p.parseName,
		Current:  p.parseCurrent,
		Parent:   p.parseParent,
	}
	p.postfix = map[rune]func(Expr) (Expr, error){
		BegGrp:  p.parseCall,
		BegPred: p.parsePredicate,
		Slash:   p.parseStep,
		Deep:    p.parseStep,
	}
	p.infix = map[rune]func(Expr) (Expr, error){
		Eq:     p.parseBinary,
		Ne:     p.parseBinary,
		Lt:     p.parseBinary,
		Le:     p.parseBinary,
		Gt:     p.parseBinary,
		Ge:     p.parseBinary,
		Add:    p.parseBinary,
		Sub:    p.parseBinary,
		Mul:    p.parseBinary,
		Div:    p.parseBinary,
		Mod:    p.parseBinary,
		Concat: p.parseBinary,
		And:    p.parseBinary,
		Or:     p.parseBinary,
		After:  p.parseBinary,
		Before: p.parseBinary,
		Comma:  p.parseList,
		Pipe:   p.parseUnion,
	}
	p.next()
	p.next()
	return p
}

func (p *Parser) Parse() (Expr, error) {
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if !p.done() {
		fmt.Println(p.curr, p.peek, p.curr.Position)
		return nil, fmt.Errorf("eof expected")
	}
	return expr, p.scan.Err()
}

func (p *Parser) parseExpr() (Expr, error) {
	return p.startExpr(powLowest)
}

func (p *Parser) startExpr(pow int) (Expr, error) {
	fn, err := p.getPrefixFn()
	if err != nil {
		return nil, err
	}
	left, err := fn()
	if err != nil {
		return nil, err
	}
	for {
		fn, err := p.getPostfixFn()
		if err != nil {
			break
		}
		left, err = fn(left)
		if err != nil {
			return nil, err
		}
	}
	for !p.done() && pow < p.powerOf() && !p.isEndOfExpr() {
		fn, err := p.getInfixFn()
		if err != nil {
			return nil, err
		}
		left, err = fn(left)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

func (p *Parser) getPrefixFn() (func() (Expr, error), error) {
	if p.is(Name) && p.isReserved() {
		switch p.currentLiteral() {
		case kwIf:
			return p.parseIf, nil
		case kwLet:
			return p.parseLet, nil
		case kwFor:
			return p.parseFor, nil
		case kwSome:
			return p.parseSome, nil
		case kwEvery:
			return p.parseEvery, nil
		default:
		}
	}
	fn, ok := p.prefix[p.curr.Type]
	if !ok {
		return nil, fmt.Errorf("unsupported prefix operator")
	}
	return fn, nil
}

func (p *Parser) getPostfixFn() (func(Expr) (Expr, error), error) {
	fn, ok := p.postfix[p.curr.Type]
	if !ok {
		return nil, fmt.Errorf("unsupported prefix operator")
	}
	return fn, nil
}

func (p *Parser) getInfixFn() (func(Expr) (Expr, error), error) {
	if p.is(Name) {
		var kind rune
		switch p.currentLiteral() {
		case kwMod:
			kind = Mod
		case kwDiv:
			kind = Div
		case kwAnd:
			kind = And
		case kwOr:
			kind = Or
		case kwIntersect:
			return p.parseIntersect, nil
		case kwExcept:
			return p.parseExcept, nil
		case kwUnion:
			return p.parseUnion, nil
		case kwEq, kwNe, kwGt, kwGe, kwLt, kwLe:
			return p.parseBinary, nil
		default:
			return nil, fmt.Errorf("unsupported infix operator")
		}
		p.curr.Type = kind
		return p.parseBinary, nil
	}
	fn, ok := p.infix[p.curr.Type]
	if !ok {
		return nil, fmt.Errorf("unsupported infix operator")
	}
	return fn, nil
}

func (p *Parser) parseNodeTest() (Expr, bool, error) {
	if !p.peekIs(BegGrp) {
		return nil, false, nil
	}
	var kind NodeType
	switch p.currentLiteral() {
	case "node":
		kind = NodeTypeNode
	case "element":
		kind = NodeTypeElem
	case "attribute":
		kind = NodeTypeAttr
	case "text":
		kind = NodeTypeText
	case "comment":
		kind = NodeTypeComment
	case "processing-instruction":
		kind = NodeTypePI
	default:
		return nil, false, nil
	}
	p.next()
	p.next()
	if !p.is(EndGrp) {
		return nil, true, fmt.Errorf("kind: %s", p.unexpectedToken())
	}
	p.next()
	nt := typeTest{
		Kind: kind,
	}
	return nt, true, nil
}

func (p *Parser) parseCall(left Expr) (Expr, error) {
	n, ok := left.(nameTest)
	if !ok {
		return nil, fmt.Errorf("name expected for function")
	}
	p.next()
	args, err := p.parseArgs()
	if err != nil {
		return nil, err
	}
	if !p.is(EndGrp) {
		return nil, fmt.Errorf("call: %s", p.unexpectedToken())
	}
	p.next()
	expr := call{
		Name: n,
		Args: args,
	}
	return expr, nil
}

func (p *Parser) parseGroup() (Expr, error) {
	p.next()
	var expr []Expr
	for !p.done() && !p.is(EndGrp) {
		e, err := p.startExpr(powLowest)
		if err != nil {
			return nil, err
		}
		expr = append(expr, e)
		if !p.is(Comma) {
			break
		}
		p.next()
	}
	if !p.is(EndGrp) {
		return nil, fmt.Errorf("group: %s", p.unexpectedToken())
	}
	p.next()
	if len(expr) == 1 {
		return expr[0], nil
	}
	return createList(expr...), nil
}

func (p *Parser) parseVariable() (Expr, error) {
	v := createVariable(p.currentLiteral())
	p.next()
	return v, nil
}

func (p *Parser) parseNumber() (Expr, error) {
	v, err := strconv.ParseFloat(p.currentLiteral(), 64)
	if err != nil {
		return nil, err
	}
	n := createNumber(v)
	p.next()
	return n, nil
}

func (p *Parser) parseLiteral() (Expr, error) {
	i := createLiteral(p.currentLiteral())
	p.next()
	return i, nil
}

func (p *Parser) parseReverse() (Expr, error) {
	u := unary{
		op: p.curr.Type,
	}
	p.next()
	expr, err := p.startExpr(powPrefix)
	if err != nil {
		return nil, err
	}
	u.right = expr
	return u, nil
}

func (p *Parser) parseBinary(left Expr) (Expr, error) {
	b := binary{
		left: left,
		op:   p.curr.Type,
	}
	if b.op == Name {
		switch p.currentLiteral() {
		case kwEq:
			b.op = ValEq
		case kwNe:
			b.op = ValNe
		case kwGt:
			b.op = ValGt
		case kwGe:
			b.op = ValGe
		case kwLt:
			b.op = ValLt
		case kwLe:
			b.op = ValLe
		default:
			return nil, fmt.Errorf("%s: unexpected keyword infix operator", p.currentLiteral())
		}
	}
	pow := p.powerOf()
	p.next()
	right, err := p.startExpr(pow)
	if err != nil {
		return nil, err
	}
	b.right = right
	return b, nil
}

func (p *Parser) parsePredicate(left Expr) (Expr, error) {
	p.next()
	expr, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	if !p.is(EndPred) {
		return nil, p.unexpectedToken()
	}
	p.next()
	pt := predicate{
		Expr:  left,
		Check: expr,
	}
	return pt, nil
}

func (p *Parser) parseRoot() (Expr, error) {
	root := createRoot()
	p.next()
	if p.isEndOfExpr() {
		return root, nil
	}
	next, err := p.startExpr(powPath)
	if err != nil {
		return nil, err
	}
	return createPath(root, next), nil
}

func (p *Parser) parseDeep() (Expr, error) {
	root := createPath(createRoot(), descendantOrSelfStep())
	p.next()
	if p.isEndOfExpr() {
		return root, nil
	}
	next, err := p.startExpr(powPath)
	if err != nil {
		return nil, err
	}
	return createPath(root, next), nil
}

func (p *Parser) parseStep(left Expr) (Expr, error) {
	if p.is(Deep) {
		left = createPath(left, descendantOrSelfStep())
	}
	p.next()
	next, err := p.startExpr(powPath)
	if err != nil {
		return nil, err
	}
	return createPath(left, next), nil
}

func (p *Parser) parseList(left Expr) (Expr, error) {
	var expr []Expr
	expr = append(expr, left)
	for p.is(Comma) {
		p.next()
		e, err := p.startExpr(powLowest)
		if err != nil {
			return nil, err
		}
		expr = append(expr, e)
	}
	return list(expr), nil
}

func (p *Parser) parseExcept(left Expr) (Expr, error) {
	p.next()
	right, err := p.startExpr(powSet)
	if err != nil {
		return nil, err
	}
	return createExcept(left, right), nil
}

func (p *Parser) parseIntersect(left Expr) (Expr, error) {
	p.next()
	right, err := p.startExpr(powSet)
	if err != nil {
		return nil, err
	}
	return createIntersect(left, right), nil
}

func (p *Parser) parseUnion(left Expr) (Expr, error) {
	p.next()
	right, err := p.startExpr(powUnion)
	if err != nil {
		return nil, err
	}
	return createUnion(left, right), nil
}

func (p *Parser) parseIf() (Expr, error) {
	p.next()
	if !p.is(BegGrp) {
		return nil, fmt.Errorf("invalid syntax, expected ( after if")
	}
	test, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	if !p.is(Name) || p.currentLiteral() != kwThen {
		return nil, fmt.Errorf("invalid syntax, expected \"then\" keyword")
	}
	p.next()
	p.pushEndFunc(endElse())
	csq, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	p.popEndFunc()
	if !p.is(Name) || p.currentLiteral() != kwElse {
		return nil, fmt.Errorf("invalid syntax, expected \"else\" keyword")
	}
	p.next()
	alt, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	cond := conditional{
		Test: test,
		Csq:  csq,
		Alt:  alt,
	}
	return cond, nil
}

func (p *Parser) parseFor() (Expr, error) {
	p.next()
	var expr loop
	for !p.done() {
		if !p.is(Variable) {
			return nil, fmt.Errorf("variable expected")
		}
		var (
			id  assign
			err error
		)
		id.Ident = p.currentLiteral()
		p.next()
		if !p.is(Name) || p.currentLiteral() != kwIn {
			return nil, fmt.Errorf("invalid syntax, expected \"in\" keyword")
		}
		p.next()
		id.Expr, err = p.parseUntilEnd(endReturn())
		if err != nil {
			return nil, err
		}

		expr.Values = append(expr.Values, id)
		if !p.is(Comma) {
			break
		}
		p.next()
	}
	if !p.is(Name) || p.currentLiteral() != kwReturn {
		return nil, fmt.Errorf("invalid syntax, expected \"return\" keyword")
	}
	p.next()
	body, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	expr.Body = body
	return expr, nil
}

func (p *Parser) parseLet() (Expr, error) {
	p.next()
	var expr let
	for !p.done() {
		if !p.is(Variable) {
			return nil, fmt.Errorf("variable expected")
		}
		var (
			id  assign
			err error
		)
		id.Ident = p.currentLiteral()
		p.next()
		if !p.is(Assign) {
			return nil, fmt.Errorf("invalid syntax, expected assignment operator")
		}
		p.next()
		id.Expr, err = p.parseUntilEnd(endReturn())
		if err != nil {
			return nil, err
		}
		expr.Values = append(expr.Values, id)
		if !p.is(Comma) {
			break
		}
		p.next()
	}
	if !p.is(Name) || p.currentLiteral() != kwReturn {
		return nil, fmt.Errorf("invalid syntax, expected \"return\" keyword")
	}
	p.next()
	body, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	expr.Body = body
	return expr, nil
}

func (p *Parser) parseSome() (Expr, error) {
	p.next()
	var expr some
	for !p.done() {
		if !p.is(Variable) {
			return nil, fmt.Errorf("variable expected")
		}
		var (
			id  assign
			err error
		)
		id.Ident = p.currentLiteral()
		p.next()
		if !p.is(Name) || p.currentLiteral() != kwIn {
			return nil, fmt.Errorf("invalid syntax, expected \"in\" keyword")
		}
		p.next()
		id.Expr, err = p.parseUntilEnd(endSatisfies())
		if err != nil {
			return nil, err
		}
		expr.Values = append(expr.Values, id)
		if !p.is(Comma) {
			break
		}
		p.next()

	}
	if !p.is(Name) || p.currentLiteral() != kwSatisfies {
		return nil, fmt.Errorf("invalid syntax, expected \"satisfies\" keyword")
	}
	p.next()
	body, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	expr.Body = body
	return expr, nil
}

func (p *Parser) parseEvery() (Expr, error) {
	p.next()
	var expr every
	for !p.done() {
		if !p.is(Variable) {
			return nil, fmt.Errorf("variable expected")
		}
		var (
			id  assign
			err error
		)
		id.Ident = p.currentLiteral()
		p.next()
		if !p.is(Name) || p.currentLiteral() != kwIn {
			return nil, fmt.Errorf("invalid syntax, expected \"in\" keyword")
		}
		p.next()
		id.Expr, err = p.parseUntilEnd(endSatisfies())
		if err != nil {
			return nil, err
		}
		expr.Values = append(expr.Values, id)
		if !p.is(Comma) {
			break
		}
		p.next()

	}
	if !p.is(Name) || p.currentLiteral() != kwSatisfies {
		return nil, fmt.Errorf("invalid syntax, expected \"satisfies\" keyword")
	}
	p.next()
	body, err := p.startExpr(powLowest)
	if err != nil {
		return nil, err
	}
	expr.Body = body
	return expr, nil
}

func (p *Parser) parseName() (Expr, error) {
	var (
		st  step
		nt  nameTest
		err error
	)
	st.axis, err = p.parseAxis()
	if err != nil {
		return nil, err
	}
	if p.peekIs(Namespace) {
		if !p.is(Mul) && !p.is(Name) {
			return nil, p.unexpectedToken()
		}
		nt.Prefix = p.currentLiteral()
		p.next()
		p.next()
	}
	if !p.is(Mul) && !p.is(Name) {
		return nil, fmt.Errorf("name: %s", p.unexpectedToken())
	}
	if nt.Prefix == "" {
		if expr, ok, err := p.parseNodeTest(); ok {
			if err != nil {
				return nil, err
			}
			if st.axis == 0 {
				st.axis = ChildAxis
			}
			st.Expr = expr
			return st, nil
		}
	}
	nt.Name = p.currentLiteral()
	p.next()
	if p.is(BegGrp) {
		if st.axis != 0 {
			return nil, fmt.Errorf("function call can not used an axis")
		}
		return p.parseCall(nt)
	}
	if st.axis == 0 {
		st.axis = ChildAxis
	}
	st.Expr = nt
	return st, nil
}

func (p *Parser) parseAttribute() (Expr, error) {
	p.next()
	var nt nameTest
	if p.peekIs(Namespace) {
		if !p.is(Mul) && !p.is(Name) {
			return nil, fmt.Errorf("attribute: %s", p.unexpectedToken())
		}
		nt.Prefix = p.currentLiteral()
		p.next()
		p.next()
	}
	if !p.is(Mul) && !p.is(Name) {
		return nil, fmt.Errorf("attribute: %s", p.unexpectedToken())
	}
	nt.Name = p.currentLiteral()
	p.next()
	return attributeStep(nt), nil
}

func (p *Parser) parseAxis() (Axis, error) {
	if !p.peekIs(AxisSep) {
		return 0, nil
	}
	if !p.is(Name) {
		return 0, p.unexpectedToken()
	}
	var axis Axis
	switch p.currentLiteral() {
	case "child":
		axis = ChildAxis
	case "descendant":
		axis = DescendantAxis
	case "ancestor":
		axis = AncestorAxis
	case "following-sibling":
		axis = FollowingSiblingAxis
	case "preceding-sibling":
		axis = PrecedingSiblingAxis
	case "following":
		axis = FollowingAxis
	case "preceding":
		axis = PrecedingAxis
	case "attribute":
		axis = AttributeAxis
	case "self":
		axis = SelfAxis
	case "descendant-or-self":
		axis = DescendantOrSelfAxis
	case "ancestor-or-self":
		axis = AncestorOrSelfAxis
	default:
		return 0, fmt.Errorf("invalid axis: %s", p.currentLiteral())
	}
	p.next()
	p.next()
	return axis, nil
}

func (p *Parser) parseArgs() ([]Expr, error) {
	var list []Expr
	for !p.done() && !p.is(EndGrp) {
		a, err := p.startExpr(powLowest)
		if err != nil {
			return nil, err
		}
		list = append(list, a)
		switch {
		case p.is(EndGrp):
		case p.is(Comma):
			p.next()
			if p.is(EndGrp) {
				return nil, fmt.Errorf("invalid syntax, expected expression after comma")
			}
		default:
			return nil, fmt.Errorf("arg: %s", p.unexpectedToken())
		}
	}
	return list, nil
}

func (p *Parser) parseCurrent() (Expr, error) {
	p.next()
	return current{}, nil
}

func (p *Parser) parseParent() (Expr, error) {
	p.next()
	return parentStep(), nil
}

func (p *Parser) parseUntilEnd(end endExprFunc) (Expr, error) {
	p.pushEndFunc(end)
	defer p.popEndFunc()
	return p.startExpr(powLowest)
}

func (p *Parser) done() bool {
	return p.is(Eof)
}

func (p *Parser) peekLiteral() string {
	if p.peekIs(Mul) {
		return "*"
	}
	return p.peek.Literal
}

func (p *Parser) currentLiteral() string {
	if p.is(Mul) {
		return "*"
	}
	return p.curr.Literal
}

func (p *Parser) peekIs(kind rune) bool {
	return p.peek.Type == kind
}

func (p *Parser) is(kind rune) bool {
	return p.curr.Type == kind
}

func (p *Parser) isReserved() bool {
	if !p.is(Name) {
		return false
	}
	switch p.currentLiteral() {
	case kwIf, kwFor, kwLet, kwSome, kwEvery:
		return true
	default:
		return false
	}
}

func (p *Parser) powerOf() int {
	kind := p.curr.Type
	if p.is(Name) {
		switch p.currentLiteral() {
		case kwMod:
			kind = Mod
		case kwDiv:
			kind = Div
		case kwAnd:
			kind = And
		case kwOr:
			kind = Or
		case kwUnion:
			kind = Pipe
		case kwIntersect, kwExcept:
			return powSet
		case kwIs, kwEq, kwNe, kwGt, kwGe, kwLt, kwLe:
			return powCmp
		default:
		}
	}
	pow, ok := bindings[kind]
	if !ok {
		pow = powLowest
	}
	return pow
}

func (p *Parser) next() {
	p.curr = p.peek
	p.peek = p.scan.Scan()
}

func (p *Parser) unexpectedToken() error {
	return fmt.Errorf("%s: unexpected token: %s", p.curr.Position, p.curr)
}

func (p *Parser) isEndOfExpr() bool {
	if n := len(p.ends); n > 0 {
		return p.ends[n-1](p)
	}
	return p.done()
}

func (p *Parser) pushEndFunc(fn endExprFunc) {
	p.ends = append(p.ends, fn)
}

func (p *Parser) popEndFunc() {
	if n := len(p.ends); n > 0 {
		p.ends = p.ends[:n-1]
	}
}

type endExprFunc func(*Parser) bool

func endExpr(fn endExprFunc) endExprFunc {
	return func(p *Parser) bool {
		return p.done() || fn(p)
	}
}

func endElse() endExprFunc {
	return endReservedWord(kwElse)
}

func endReturn() endExprFunc {
	return endReservedWord(kwReturn)
}

func endSatisfies() endExprFunc {
	return endReservedWord(kwSatisfies)
}

func endReservedWord(kw string) endExprFunc {
	return func(p *Parser) bool {
		if p.is(Name) && p.currentLiteral() == kw {
			if p.peekIs(Name) && p.peekLiteral() == kw {
				return false
			}
			return true
		}
		return false
	}
}
