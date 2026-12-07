package xml

import (
	"fmt"
	"slices"
	"strings"
)

type NodeType uint8

const (
	DocumentNode NodeType = iota
	ElementNode
	AttrNode
	TextNode
	CommentNode
	PINode
)

type Node interface {
	Type() NodeType
	Parent() Node
	Position() int
	Content() string
}

type mutableNode interface {
	Node
	setParent(Node)
	setPosition(int)
}

type Document struct {
	Children []Node
}

func NewDocument(root Node) *Document {
	doc := new(Document)
	doc.Children = append(doc.Children, root)
	return doc
}

func (d *Document) AppendElement(name Name) (Node, error) {
	return nil, nil
}

func (d *Document) AppendPI(name Name, data string) (Node, error) {
	return nil, nil
}

func (d *Document) AppendText(str string) (Node, error) {
	return nil, nil
}

func (d *Document) AppendComment(str string) (Node, error) {
	return nil, nil
}

func (d *Document) Root() (Node, error) {
	for _, c := range d.Children {
		el, ok := c.(*Element)
		if ok {
			return el, nil
		}
	}
	return nil, fmt.Errorf("missing root")
}

func (d *Document) Content() string {
	r, err := d.Root()
	if err != nil {
		return ""
	}
	return r.Content()
}

func (*Document) Parent() Node {
	return nil
}

func (*Document) Position() int {
	return 0
}

func (*Document) Type() NodeType {
	return DocumentNode
}

type Element struct {
	Name
	NS         []Namespace
	Attributes []*Attribute
	Children   []Node

	parent   Node
	position int
}

func NewElement(name Name) *Element {
	return &Element{
		Name: name,
	}
}

func (e *Element) Leaf() bool {
	return len(e.Children) == 0
}

func (e *Element) Parent() Node {
	return e.parent
}

func (e *Element) Position() int {
	if e.parent == nil {
		return 0
	}
	return e.position
}

func (e *Element) Content() string {
	var content strings.Builder
	for _, c := range e.Children {
		if c, ok := c.(interface{ Content() string }); ok {
			content.WriteString(c.Content())
		}
	}
	return content.String()
}

func (e *Element) AppendElement(name Name) (Node, error) {
	el := NewElement(name)
	if err := e.AppendChild(el); err != nil {
		return nil, err
	}
	return el, nil
}

func (e *Element) AppendPI(name Name, data string) (Node, error) {
	pi := NewPI(name, data)
	if err := e.AppendChild(pi); err != nil {
		return nil, err
	}
	return pi, nil
}

func (e *Element) AppendText(str string) (Node, error) {
	txt := NewText(str)
	if err := e.AppendChild(txt); err != nil {
		return nil, err
	}
	return txt, nil
}

func (e *Element) AppendComment(str string) (Node, error) {
	cmt := NewComment(str)
	if err := e.AppendChild(cmt); err != nil {
		return nil, err
	}
	return cmt, nil
}

func (e *Element) AppendChild(child Node) error {
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}
	if p, ok := child.Parent().(interface{ RemoveChild(Node) error }); ok {
		err := r.RemoveChild(child)
		if err != nil {
			return err
		}
	}
	if mn, ok := child.(mutableNode); ok {
		mn.setParent(e)
		mn.setPosition(len(e.Children) + 1)
		e.Children = append(e.Children, child)
	} else {
		return fmt.Errorf("node can not be attached to parent")
	}
	return nil
}

func (e *Element) PrependChild(child Node) error {
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}
	if p, ok := child.Parent().(interface{ RemoveChild(Node) error }); ok {
		err := r.RemoveChild(child)
		if err != nil {
			return err
		}
	}
	if mn, ok := child.(mutableNode); ok {
		mn.setParent(e)
		mn.setPosition(len(e.Children) + 1)
		e.Children = append([]Node{child}, e.Children)
		for i := range e.Children[1:] {
			x, ok := e.Children[i+1].(*Element)
			if !ok {
				continue
			}
			x.setPosition(i+1)
		}
	} else {
		return fmt.Errorf("node can not be attached to parent")
	}
	return nil
}

func (e *Element) RemoveChild(child Node) error {
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}
	if pos := el.Position()-1; pos >= 0 && pos < len(e.Children) {
		e.Children = slices.Delete(el.Children, pos, 1)
		el.setParent(nil)
		el.setPosition(0)
	}
	return nil
}

func (e *Element) ReplaceChild(child, old Node) error {
	el, ok := old.(*Element)
	if !ok {
		return fmt.Errorf("element expected")
	}
	c, ok := child.(*Element)
	if !ok {
		return fmt.Errorf("element expected")
	}
	if el.position >= 1 && el.position <= len(e.Children) {
		e.Children[el.position-1] = c
		c.setParent(e)
		c.setPosition(el.position)
		p, ok := el.parent.(*Element)
		if !ok {

		}
		if err := p.RemoveChild(old); err != nil {
			return err
		}
	}
	return nil
}

func (e *Element) InsertBefore(child, ref Node) error {
	el, ok := ref.(*Element)
	if !ok {
		return fmt.Errorf("element expected")
	}
	c, ok := child.(*Element)
	if !ok {
		return fmt.Errorf("element expected")
	}
	if el.position >= 1 && el.position <= len(e.Children) {
		e.Children = slices.Insert(e.Children, e.position-2, child)
		c.setParent(e)
		c.setPosition(el.position - 2)
		for i := range e.Children[:c.position] {
			x, ok := e.Children[i].(*Element)
			if !ok {
				continue
			}
			x.setPosition(i + 1)
		}
	}
	return nil
}

func (e *Element) InsertAfter(child, ref Node) error {
	el, ok := ref.(*Element)
	if !ok {
		return fmt.Errorf("element expected")
	}
	c, ok := child.(*Element)
	if !ok {
		return fmt.Errorf("element expected")
	}
	if el.position >= 1 && el.position <= len(e.Children) {
		e.Children = slices.Insert(e.Children, e.position, child)
		c.setParent(e)
		c.setPosition(el.position + 1)
		for i := range e.Children[c.position:] {
			x, ok := e.Children[c.position+i].(*Element)
			if !ok {
				continue
			}
			x.setPosition(c.position + i + 1)
		}
	}
	return nil
}

func (e *Element) AddAttribute(attr *Attribute) error {
	ok := slices.ContainsFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(attr.Name)
	})
	if ok {
		return fmt.Errorf("attribute already defined")
	}
	attr.setParent(e)
	attr.setPosition(len(e.Attributes) + 1)
	e.Attributes = append(e.Attributes, attr)
	return nil
}

func (e *Element) SetAttribute(name Name, value string) error {
	ok := slices.ContainsFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(name)
	})
	if ok {
		return fmt.Errorf("attribute already defined")
	}
	attr := NewAttribute(name, value)
	attr.setParent(e)
	attr.setPosition(len(e.Attributes) + 1)
	e.Attributes = append(e.Attributes, attr)
	return nil
}

func (e *Element) RemoveAttribute(name Name) error {
	ix := slices.IndexFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(name)
	})
	if ix < 0 {
		return fmt.Errorf("attribute not set")
	}
	e.Attributes[ix].setParent(nil)
	for i := range e.Attributes[ix+1:] {
		e.Attributes[ix+i].setPosition(e.Attributes[ix+i].position - 1)
	}
	e.Attributes = slices.Delete(e.Attributes, ix, 1)
	return nil
}

func (e *Element) ReplaceAttribute(name Name, value string) error {
	ix := slices.IndexFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(name)
	})
	if ix < 0 {
		return fmt.Errorf("attribute not set")
	}
	e.Attributes[ix].Value = value
	return nil
}

func (e *Element) Elements() []*Element {
	var all []*Element
	for i := range e.Children {
		el, ok := e.Children[i].(*Element)
		if ok {
			all = append(all, el)
		}
	}
	return all
}

func (e *Element) FirstChild() Node {
	n := len(e.Children)
	if n == 0 {
		return nil
	}
	return e.Children[0]
}

func (e *Element) LastChild() Node {
	n := len(e.Children)
	if n == 0 {
		return nil
	}
	return e.Children[n-1]
}

func (e *Element) ElementByName(name string) (*Element, error) {
	all := e.ElementsByName(name)
	if len(all) == 0 {
		return nil, fmt.Errorf("empty set")
	}
	return all[0], nil
}

func (e *Element) ElementsByName(name string) []*Element {
	var list []*Element
	for _, c := range e.Children {
		el, ok := c.(*Element)
		if !ok {
			continue
		}
		if el.Local == name {
			list = append(list, el)
		}
	}
	return list
}

func (*Element) Type() NodeType {
	return ElementNode
}

func (e *Element) setParent(parent Node) {
	e.parent = parent
}

func (e *Element) setPosition(at int) {
	e.position = at
}

type Attribute struct {
	Name
	Value string

	parent   Node
	position int
}

func NewAttribute(name Name, value string) *Attribute {
	return &Attribute{
		Name:  name,
		Value: value,
	}
}

func (a *Attribute) Parent() Node {
	return a.parent
}

func (a *Attribute) Position() int {
	return a.position
}

func (a *Attribute) Content() string {
	return a.Value
}

func (*Attribute) Type() NodeType {
	return AttrNode
}

func (a *Attribute) setParent(parent Node) {
	a.parent = parent
}

func (a *Attribute) setPosition(at int) {
	a.position = at
}

type Text struct {
	Value    string
	parent   Node
	position int
}

func NewText(text string) *Text {
	return &Text{
		Value: text,
	}
}

func (t *Text) Parent() Node {
	return t.parent
}

func (t *Text) Position() int {
	if t.parent == nil {
		return 0
	}
	return t.position
}

func (t *Text) Content() string {
	return t.Value
}

func (*Text) Type() NodeType {
	return TextNode
}

func (t *Text) setParent(parent Node) {
	t.parent = parent
}

func (t *Text) setPosition(at int) {
	t.position = at
}

type Comment struct {
	Value    string
	parent   Node
	position int
}

func NewComment(text string) *Comment {
	return &Comment{
		Value: text,
	}
}

func (c *Comment) Parent() Node {
	return c.parent
}

func (c *Comment) Position() int {
	if c.parent == nil {
		return 0
	}
	return c.position
}

func (c *Comment) Content() string {
	return c.Value
}

func (*Comment) Type() NodeType {
	return CommentNode
}

func (c *Comment) setParent(parent Node) {
	c.parent = parent
}

func (c *Comment) setPosition(at int) {
	c.position = at
}

type PI struct {
	Name
	Data     string
	parent   Node
	position int
}

func NewPI(name Name, data string) *PI {
	return &PI{
		Name: name,
		Data: data,
	}
}

func (p *PI) Parent() Node {
	return p.parent
}

func (p *PI) Position() int {
	if p.parent == nil {
		return 0
	}
	return p.position
}

func (p *PI) Content() string {
	return p.Data
}

func (*PI) Type() NodeType {
	return PINode
}

func (p *PI) setParent(parent Node) {
	p.parent = parent
}

func (p *PI) setPosition(at int) {
	p.position = at
}
