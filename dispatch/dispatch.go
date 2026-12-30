package dispatch

import (
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/midbel/angle/xml"
)

type Result uint16

const (
	Ok Result = 1 << iota
	Done

	Once Result = 1 << 8
)

func (r Result) Result() Result {
	return r &^ Once
}

func (r Result) Done() bool {
	return r.Result() == Done
}

func (r Result) Once() bool {
	return r&Once == Once
}

type (
	OnElementFunc func(*Reader, Path, xml.Element) (Result, error)
	OnTextFunc    func(*Reader, Path, xml.Text) (Result, error)
	OnPiFunc      func(*Reader, Path, xml.PI) (Result, error)
	OnCommentFunc func(*Reader, Path, xml.Comment) (Result, error)
	OnTypeFunc    func(*Reader, Path, xml.Node) (Result, error)
)

type Policy uint8

const (
	Default Policy = iota
	Exclusive
)

var (
	errDone      = errors.New("done")
	errExclusive = errors.New("exclusive")
)

type Reader struct {
	stack      []*listeners
	policy     Policy
	defaultURI string
	namespaces []xml.Namespace
}

func New() *Reader {
	r, _ := NewWithPolicy(Default)
	return r
}

func NewWithPolicy(policy Policy) (*Reader, error) {
	switch policy {
	case Default, Exclusive:
	default:
		return nil, fmt.Errorf("invalid policy given")
	}
	w := new(Reader)
	w.policy = policy
	w.Push()
	return w, nil
}

func (r *Reader) Read(rs io.Reader) error {
	rx := xml.NewReader(rs)
	return rx.Read(createHandler(r))
}

func (r *Reader) SetDefaultNamespace(uri string) {
	// r.RegisterNS("", uri)
	r.defaultURI = uri
}

func (r *Reader) RegisterNS(prefix, uri string) {
	ns := xml.Namespace{
		Prefix: prefix,
		URI:    uri,
	}
	ix := slices.IndexFunc(r.namespaces, func(n xml.Namespace) bool {
		return n.Equal(ns)
	})
	if ix < 0 {
		r.namespaces = append(r.namespaces, ns)
	}
}

func (r *Reader) UnregisterNS(prefix string) {
	r.namespaces = slices.DeleteFunc(r.namespaces, func(ns xml.Namespace) bool {
		return ns.Prefix == prefix
	})
}

func (r *Reader) OnElement(name xml.Name, fn OnElementFunc) error {
	if fn == nil {
		return nil
	}
	name, err := r.updateName(name)
	if err != nil {
		return err
	}
	r.OnOpen(name, fn)
	r.OnClose(name, fn)
	return nil
}

func (r *Reader) OnAny(fn OnElementFunc) error {
	if fn == nil {
		return nil
	}
	r.OnOpenAny(fn)
	r.OnCloseAny(fn)
	return nil
}

func (r *Reader) OnType(kind xml.NodeType, fn OnTypeFunc) error {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnType(kind, fn)
	}
	return nil
}

func (r *Reader) OnTypeOnce(kind xml.NodeType, fn OnTypeFunc) error {
	cb := func(rs *Reader, ps Path, node xml.Node) (Result, error) {
		res, err := fn(rs, ps, node)
		return Once | res, err
	}
	return r.OnType(kind, cb)
}

func (r *Reader) OnTypeAny(fn OnTypeFunc) error {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnTypeAny(fn)
	}
	return nil
}

func (r *Reader) OnTypeAnyOnce(fn OnTypeFunc) error {
	cb := func(rs *Reader, ps Path, node xml.Node) (Result, error) {
		res, err := fn(rs, ps, node)
		return Once | res, err
	}
	return r.OnTypeAny(cb)
}

func (r *Reader) OnOpenOnce(name xml.Name, fn OnElementFunc) error {
	cb := func(r *Reader, p Path, el xml.Element) (Result, error) {
		res, err := fn(r, p, el)
		return Once | res, err
	}
	return r.OnOpen(name, cb)
}

func (r *Reader) OnOpen(name xml.Name, fn OnElementFunc) error {
	name, err := r.updateName(name)
	if err != nil {
		return err
	}
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnOpen(name, fn)
	}
	return nil
}

func (r *Reader) OnOpenAnyOnce(fn OnElementFunc) error {
	cb := func(r *Reader, p Path, el xml.Element) (Result, error) {
		res, err := fn(r, p, el)
		return Once | res, err
	}
	return r.OnOpenAny(cb)
}

func (r *Reader) OnOpenAny(fn OnElementFunc) error {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnOpenAny(fn)
	}
	return nil
}

func (r *Reader) OnCloseOnce(name xml.Name, fn OnElementFunc) error {
	cb := func(r *Reader, p Path, el xml.Element) (Result, error) {
		res, err := fn(r, p, el)
		return Once | res, err
	}
	return r.OnClose(name, cb)
}

func (r *Reader) OnClose(name xml.Name, fn OnElementFunc) error {
	name, err := r.updateName(name)
	if err != nil {
		return err
	}
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnClose(name, fn)
	}
	return nil
}

func (r *Reader) OnCloseAnyOnce(fn OnElementFunc) error {
	cb := func(r *Reader, p Path, el xml.Element) (Result, error) {
		res, err := fn(r, p, el)
		return Once | res, err
	}
	return r.OnCloseAny(cb)
}

func (r *Reader) OnCloseAny(fn OnElementFunc) error {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnCloseAny(fn)
	}
	return nil
}

func (r *Reader) OnPI(name xml.Name, fn OnPiFunc) error {
	name, err := r.updateName(name)
	if err != nil {
		return err
	}
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnPi(name, fn)
	}
	return nil
}

func (r *Reader) OnPiOnce(name xml.Name, fn OnPiFunc) error {
	cb := func(r *Reader, p Path, pi xml.PI) (Result, error) {
		res, err := fn(r, p, pi)
		return Once | res, err
	}
	return r.OnPI(name, cb)
}

func (r *Reader) OnComment(fn OnCommentFunc) {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnComment(fn)
	}
}

func (r *Reader) OnCommentOnce(fn OnCommentFunc) {
	cb := func(r *Reader, p Path, cmt xml.Comment) (Result, error) {
		res, err := fn(r, p, cmt)
		return Once | res, err
	}
	r.OnComment(cb)
}

func (r *Reader) OnText(fn OnTextFunc) {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnText(fn)
	}
}

func (r *Reader) OnTextOnce(fn OnTextFunc) {
	cb := func(r *Reader, p Path, txt xml.Text) (Result, error) {
		res, err := fn(r, p, txt)
		return Once | res, err
	}
	r.OnText(cb)
}

func (r *Reader) OnOpenPathOnce(path string, fn OnElementFunc) error {
	cb := func(r *Reader, p Path, el xml.Element) (Result, error) {
		res, err := fn(r, p, el)
		return Once | res, err
	}
	return r.OnOpenPath(path, cb)
}

func (r *Reader) OnOpenPath(path string, fn OnElementFunc) error {
	ps, err := parsePath(path, r.defaultURI, r.namespaces)
	if err != nil {
		return err
	}
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnOpenPath(ps, fn)
	}
	return nil
}

func (r *Reader) OnClosePathOnce(path string, fn OnElementFunc) error {
	cb := func(r *Reader, p Path, el xml.Element) (Result, error) {
		res, err := fn(r, p, el)
		return Once | res, err
	}
	return r.OnClosePath(path, cb)
}

func (r *Reader) OnClosePath(path string, fn OnElementFunc) error {
	ps, err := parsePath(path, r.defaultURI, r.namespaces)
	if err != nil {
		return err
	}
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnClosePath(ps, fn)
	}
	return nil
}

func (r *Reader) Push() {
	s := createListeners()
	r.stack = append(r.stack, s)
}

func (r *Reader) Pop() {
	if i := len(r.stack); i >= 1 {
		r.stack = r.stack[:i-1]
	}
}

func (r *Reader) updateName(name xml.Name) (xml.Name, error) {
	if name.URI != "" {
		return name, nil
	}
	if name.URI == "" && name.Prefix != "" {
		ix := slices.IndexFunc(r.namespaces, func(n xml.Namespace) bool {
			return n.Prefix == name.Prefix
		})
		if ix < 0 {
			return name, fmt.Errorf("%s: unregistered prefix", name.Prefix)
		}
		name.URI = r.namespaces[ix].URI
	} else if name.URI == "" && name.Prefix == "" {
		name.URI = r.defaultURI
	}
	return name, nil
}

func (r *Reader) snapshot() []*listeners {
	return slices.Clone(r.stack)
}

func (r *Reader) dispatchOpen(ps Path, el xml.Element) error {
	var (
		dispatchers = []func(*listeners, Path, xml.Element) error{
			r.dispatchOpenPath,
			r.dispatchOpenElem,
			r.dispatchOpenAny,
		}
		stack = r.snapshot()
	)
	for i := len(stack) - 1; i >= 0; i-- {
		for _, fn := range dispatchers {
			err := fn(stack[i], ps, el)
			if errors.Is(err, errDone) {
				return nil
			} else if errors.Is(err, errExclusive) {
				break
			} else if err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Reader) dispatchClose(ps Path, el xml.Element) error {
	dispatchers := []func(*listeners, Path, xml.Element) error{
		r.dispatchClosePath,
		r.dispatchCloseElem,
		r.dispatchCloseAny,
	}
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for _, fn := range dispatchers {
			err := fn(stack[i], ps, el)
			if errors.Is(err, errDone) {
				return nil
			} else if errors.Is(err, errExclusive) {
				break
			} else if err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Reader) dispatchOpenPath(stack *listeners, ps Path, el xml.Element) error {
	set := stack.OpenPathFuncs(ps)
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, el)
		if res.Once() {
			stack.DetachOpenPath(ps, j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchOpenElem(stack *listeners, ps Path, el xml.Element) error {
	set := stack.OpenFuncs(el.Name)
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, el)
		if res.Once() {
			stack.DetachOpen(el.Name, j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchOpenAny(stack *listeners, ps Path, el xml.Element) error {
	set := stack.OpenAnyFuncs()
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, el)
		if res.Once() {
			stack.DetachOpenAny(j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchClosePath(stack *listeners, ps Path, el xml.Element) error {
	set := stack.ClosePathFuncs(ps)
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, el)
		if res.Once() {
			stack.DetachClosePath(ps, j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchCloseElem(stack *listeners, ps Path, el xml.Element) error {
	set := stack.CloseFuncs(el.Name)
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, el)
		if res.Once() {
			stack.DetachClose(el.Name, j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchCloseAny(stack *listeners, ps Path, el xml.Element) error {
	set := stack.CloseAnyFuncs()
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, el)
		if res.Once() {
			stack.DetachCloseAny(j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchPI(ps Path, pi xml.PI) error {
	handle := func(stack *listeners, ps Path, pi *xml.PI) error {
		set := stack.PiFuncs(pi.Name)
		if len(set) == 0 {
			return nil
		}
		for j, fn := range set {
			res, err := fn(r, ps, *pi)
			if res.Once() {
				stack.DetachPI(*pi, j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return errDone
			}
		}
		return r.exitDispatch()
	}
	return r.dispatchNode(ps, &pi, handle)
}

func (r *Reader) dispatchText(ps Path, txt xml.Text) error {
	handle := func(stack *listeners, ps Path, txt *xml.Text) error {
		set := stack.TextFuncs()
		if len(set) == 0 {
			return nil
		}
		for j, fn := range set {
			res, err := fn(r, ps, *txt)
			if res.Once() {
				stack.DetachText(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return errDone
			}
		}
		return r.exitDispatch()
	}
	return r.dispatchNode(ps, &txt, handle)
}

func (r *Reader) dispatchComment(ps Path, cmt xml.Comment) error {
	handle := func(stack *listeners, ps Path, cmt *xml.Comment) error {
		set := stack.CommentFuncs()
		if len(set) == 0 {
			return nil
		}
		for j, fn := range set {
			res, err := fn(r, ps, *cmt)
			if res.Once() {
				stack.DetachComment(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return errDone
			}
		}
		return r.exitDispatch()
	}
	return r.dispatchNode(ps, &cmt, handle)
}

func (r *Reader) dispatchNode[T dispatchNodeType](ps Path, node T, handle func(*listeners, Path, T) error) error {
	types := []func(*listeners, Path, xml.Node) error{
		r.dispatchType,
		r.dispatchTypeAny,
	}

	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		err := handle(stack[i], ps, node)
		if errors.Is(err, errDone) {
			return nil
		} else if errors.Is(err, errExclusive) {
			break
		} else if err != nil {
			return err
		}

		for _, fn := range types {
			err := fn(stack[i], ps, node)
			if errors.Is(err, errDone) {
				return nil
			} else if errors.Is(err, errExclusive) {
				break
			} else if err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Reader) dispatchType(stack *listeners, ps Path, node xml.Node) error {
	set := stack.TypeFuncs(node.Type())
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, node)
		if res.Once() {
			stack.DetachType(node.Type(), j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) dispatchTypeAny(stack *listeners, ps Path, node xml.Node) error {
	set := stack.TypeAnyFuncs()
	if len(set) == 0 {
		return nil
	}
	for j, fn := range set {
		res, err := fn(r, ps, node)
		if res.Once() {
			stack.DetachTypeAny(j)
		}
		if err != nil {
			return err
		}
		if res.Done() {
			return errDone
		}
	}
	return r.exitDispatch()
}

func (r *Reader) exitDispatch() error {
	if r.policy == Exclusive {
		return errExclusive
	}
	return nil
}
