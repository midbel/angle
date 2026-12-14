package dispatch

import (
	"fmt"
	"io"
	"slices"
	"strings"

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
	OnElementFunc func(*Reader, xml.Element) (Result, error)
	OnTextFunc    func(*Reader, xml.Text) (Result, error)
	OnPiFunc      func(*Reader, xml.PI) (Result, error)
	OnCommentFunc func(*Reader, xml.Comment) (Result, error)
)

type Policy uint8

const (
	Default Policy = iota
	Exclusive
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
	slices.DeleteFunc(r.namespaces, func(ns xml.Namespace) bool {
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

func (r *Reader) OnOpenOnce(name xml.Name, fn OnElementFunc) error {
	cb := func(r *Reader, el xml.Element) (Result, error) {
		res, err := fn(r, el)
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
	cb := func(r *Reader, el xml.Element) (Result, error) {
		res, err := fn(r, el)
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
	cb := func(r *Reader, el xml.Element) (Result, error) {
		res, err := fn(r, el)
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
	cb := func(r *Reader, el xml.Element) (Result, error) {
		res, err := fn(r, el)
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

func (r *Reader) OnPiOnce(name xml.Name, fn OnPiFunc) error {
	cb := func(r *Reader, pi xml.PI) (Result, error) {
		res, err := fn(r, pi)
		return Once | res, err
	}
	return r.OnPI(name, cb)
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

func (r *Reader) OnComment(fn OnCommentFunc) {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnComment(fn)
	}
}

func (r *Reader) OnTextOnce(fn OnTextFunc) {
	cb := func(r *Reader, txt xml.Text) (Result, error) {
		res, err := fn(r, txt)
		return Once | res, err
	}
	r.OnText(cb)
}

func (r *Reader) OnText(fn OnTextFunc) {
	if i := len(r.stack) - 1; i >= 0 {
		r.stack[i].OnText(fn)
	}
}

func (r *Reader) OnPathOnce(path string, fn OnElementFunc) error {
	ps, err := parsePath(path, r.defaultURI, r.namespaces)
	if err != nil {
		return err
	}
	_ = ps
	return nil
}

func (r *Reader) OnPath(path string, fn OnElementFunc) error {
	ps, err := parsePath(path, r.defaultURI, r.namespaces)
	if err != nil {
		return err
	}
	_ = ps
	return nil
}

func (r *Reader) Push() {
	s := &listeners{
		onOpen:  make(map[xml.Name][]OnElementFunc),
		onClose: make(map[xml.Name][]OnElementFunc),
		onPi:    make(map[xml.Name][]OnPiFunc),
	}
	r.stack = append(r.stack, s)
}

func (r *Reader) Pop() {
	if i := len(r.stack); i > 1 {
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
	}
	return name, nil
}

func (r *Reader) snapshot() []*listeners {
	return slices.Clone(r.stack)
}

func (r *Reader) dispatchOpen(el xml.Element) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].OpenFuncs(el.Name) {
			res, err := fn(r, el)
			if res.Once() {
				stack[i].DetachOpen(el.Name, j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
		for j, fn := range stack[i].OpenAnyFuncs() {
			res, err := fn(r, el)
			if res.Once() {
				stack[i].DetachOpenAny(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

func (r *Reader) dispatchOpenAny(el xml.Element) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].OpenAnyFuncs() {
			res, err := fn(r, el)
			if res.Once() {
				stack[i].DetachOpenAny(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

func (r *Reader) dispatchClose(el xml.Element) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].CloseFuncs(el.Name) {
			res, err := fn(r, el)
			if res.Once() {
				stack[i].DetachClose(el.Name, j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
		for j, fn := range stack[i].CloseAnyFuncs() {
			res, err := fn(r, el)
			if res.Once() {
				stack[i].DetachCloseAny(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

func (r *Reader) dispatchCloseAny(el xml.Element) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].CloseAnyFuncs() {
			res, err := fn(r, el)
			if res.Once() {
				stack[i].DetachCloseAny(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

func (r *Reader) dispatchPI(pi xml.PI) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].PiFuncs(pi.Name) {
			res, err := fn(r, pi)
			if res.Once() {
				stack[i].DetachPI(pi, j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

func (r *Reader) dispatchText(txt xml.Text) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].TextFuncs() {
			res, err := fn(r, txt)
			if res.Once() {
				stack[i].DetachText(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

func (r *Reader) dispatchComment(cmt xml.Comment) error {
	stack := r.snapshot()
	for i := len(stack) - 1; i >= 0; i-- {
		for j, fn := range stack[i].CommentFuncs() {
			res, err := fn(r, cmt)
			if res.Once() {
				stack[i].DetachComment(j)
			}
			if err != nil {
				return err
			}
			if res.Done() {
				return nil
			}
		}
	}
	return nil
}

type handler struct {
	in    *Reader
	stack Path
}

func createHandler(in *Reader) xml.Handler {
	return &handler{
		in: in,
	}
}

func (h *handler) OnStartElement(el xml.Element, self bool) error {
	h.stack.Push(el.Name)
	err := h.in.dispatchOpen(el)
	if err == nil && self {
		return h.in.dispatchClose(el)
	}
	return err
}

func (h *handler) OnCloseElement(name xml.Name) error {
	el := xml.Element{
		Name: name,
	}
	last, ok := h.stack.Last()
	if ok && !last.Equal(name) {
		return fmt.Errorf("close element mismatched")
	}
	h.stack.Pop()
	return h.in.dispatchClose(el)
}

func (h *handler) OnText(txt xml.Text) error {
	return h.in.dispatchText(txt)
}

func (h *handler) OnComment(cmt xml.Comment) error {
	return h.in.dispatchComment(cmt)
}

func (h *handler) OnPI(pi xml.PI) error {
	return h.in.dispatchPI(pi)
}

type listeners struct {
	onOpen     map[xml.Name][]OnElementFunc
	onClose    map[xml.Name][]OnElementFunc
	onPi       map[xml.Name][]OnPiFunc
	onOpenAny  []OnElementFunc
	onCloseAny []OnElementFunc
	onText     []OnTextFunc
	onComment  []OnCommentFunc
}

func (i *listeners) CommentFuncs() []OnCommentFunc {
	return slices.Clone(i.onComment)
}

func (i *listeners) OnComment(fn OnCommentFunc) {
	if fn == nil {
		return
	}
	i.onComment = append(i.onComment, fn)
}

func (i *listeners) DetachComment(at int) {
	if at < 0 || at >= len(i.onComment) {
		return
	}
	i.onComment = slices.Delete(i.onComment, at, at+1)
}

func (i *listeners) TextFuncs() []OnTextFunc {
	return slices.Clone(i.onText)
}

func (i *listeners) OnText(fn OnTextFunc) {
	if fn == nil {
		return
	}
	i.onText = append(i.onText, fn)
}

func (i *listeners) DetachText(at int) {
	if at < 0 || at >= len(i.onText) {
		return
	}
	i.onText = slices.Delete(i.onText, at, at+1)
}

func (i *listeners) PiFuncs(name xml.Name) []OnPiFunc {
	return slices.Clone(i.onPi[name])
}

func (i *listeners) OnPi(name xml.Name, fn OnPiFunc) {
	if fn == nil {
		return
	}
	i.onPi[name] = append(i.onPi[name], fn)
}

func (i *listeners) DetachPI(pi xml.PI, at int) {
	if at < 0 || at >= len(i.onPi[pi.Name]) {
		return
	}
	i.onPi[pi.Name] = slices.Delete(i.onPi[pi.Name], at, at+1)
}

func (i *listeners) OpenAnyFuncs() []OnElementFunc {
	return slices.Clone(i.onOpenAny)
}

func (i *listeners) OnOpenAny(fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onOpenAny = append(i.onOpenAny, fn)
}

func (i *listeners) DetachOpenAny(at int) {
	if at < 0 || at >= len(i.onOpenAny) {
		return
	}
	i.onOpenAny = slices.Delete(i.onOpenAny, at, at+1)
}

func (i *listeners) CloseAnyFuncs() []OnElementFunc {
	return slices.Clone(i.onCloseAny)
}

func (i *listeners) OnCloseAny(fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onCloseAny = append(i.onCloseAny, fn)
}

func (i *listeners) DetachCloseAny(at int) {
	if at < 0 || at >= len(i.onCloseAny) {
		return
	}
	i.onCloseAny = slices.Delete(i.onCloseAny, at, at+1)
}

func (i *listeners) OpenFuncs(name xml.Name) []OnElementFunc {
	return slices.Clone(i.onOpen[name])
}

func (i *listeners) OnOpen(name xml.Name, fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onOpen[name] = append(i.onOpen[name], fn)
}

func (i *listeners) DetachOpen(name xml.Name, at int) {
	if at < 0 || at >= len(i.onOpen[name]) {
		return
	}
	i.onOpen[name] = slices.Delete(i.onOpen[name], at, at+1)
}

func (i *listeners) CloseFuncs(name xml.Name) []OnElementFunc {
	return slices.Clone(i.onClose[name])
}

func (i *listeners) OnClose(name xml.Name, fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onClose[name] = append(i.onClose[name], fn)
}

func (i *listeners) DetachClose(name xml.Name, at int) {
	if at < 0 || at >= len(i.onClose[name]) {
		return
	}
	i.onClose[name] = slices.Delete(i.onClose[name], at, at+1)
}

type Path []xml.Name

func (p *Path) Push(n xml.Name) {
	*p = append(*p, n)
}

func (p *Path) Pop() {
	if n := len(*p); n > 1 {
		*p = (*p)[:n-1]
	}
}

func (p *Path) Last() (xml.Name, bool) {
	var (
		name xml.Name
		ok   bool
	)
	if n := len(*p); n > 1 {
		name, ok = (*p)[n-1], true
	}
	return name, ok
}

func parsePath(in, defaultURI string, ns []xml.Namespace) (Path, error) {
	if in != "" && in[0] != '/' {
		return nil, fmt.Errorf("absolute path needed")
	}
	var all Path
	for _, ps := range strings.Split(in[1:], "/") {
		if ps == "" {
			return nil, fmt.Errorf("empty name not allowed")
		}
		var uri string
		prefix, name, ok := strings.Cut(ps, ":")
		if !ok {
			name = prefix
			prefix = ""
			uri = defaultURI
		} else {
			if prefix == "" || name == "" || strings.Contains(name, ":") {
				return nil, fmt.Errorf("%q: invalid qualified name", ps)
			}

			ix := slices.IndexFunc(ns, func(n xml.Namespace) bool {
				return n.Prefix == prefix
			})
			if ix < 0 {
				return nil, fmt.Errorf("%s: prefix not defined", prefix)
			}
			uri = ns[ix].URI
		}
		x := xml.NewQualifiedName(name, prefix, uri)
		all.Push(x)
	}
	return all, nil
}
