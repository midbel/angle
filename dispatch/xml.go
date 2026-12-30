package dispatch

import (
	"fmt"
	"slices"
	"strings"

	"github.com/midbel/angle/xml"
)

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
	for i := range el.Attributes {
		v, err := xml.UnescapeString(el.Attributes[i].Value)
		if err != nil {
			return err
		}
		el.Attributes[i].Value = v
	}
	err := h.in.dispatchOpen(h.copyPath(), el)
	if err == nil && self {
		defer h.stack.Pop()
		return h.in.dispatchClose(h.copyPath(), el)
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
	if err := h.in.dispatchClose(h.copyPath(), el); err != nil {
		return err
	}
	h.stack.Pop()
	return nil
}

func (h *handler) OnText(txt xml.Text) error {
	return h.in.dispatchText(h.copyPath(), txt)
}

func (h *handler) OnComment(cmt xml.Comment) error {
	return h.in.dispatchComment(h.copyPath(), cmt)
}

func (h *handler) OnPI(pi xml.PI) error {
	return h.in.dispatchPI(h.copyPath(), pi)
}

func (h *handler) copyPath() Path {
	return h.stack.Clone()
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

func (p *Path) Equal(other Path) bool {
	if len(other) != len(*p) {
		return false
	}
	for i := len(other) - 1; i >= 0; i-- {
		if !other[i].Equal((*p)[i]) {
			return false
		}
	}
	return true
}

func (p *Path) Clone() Path {
	return slices.Clone(*p)
}

func (p *Path) String() string {
	var str strings.Builder
	for i, n := range *p {
		if i > 0 {
			str.WriteRune('>')
		}
		str.WriteString(n.ExpandedName())
	}
	return str.String()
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

type dispatchNodeType interface {
	xml.Node
	*xml.Comment | *xml.Text | *xml.PI
}
