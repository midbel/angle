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

type DOM interface {
	AppendChild(Node) error
	PrependChild(Node) error
	ReplaceChild(Node, Node) error
	RemoveChild(Node) error

	InsertBefore(Node, Node) error
	InsertAfter(Node, Node) error
}

type mutableNode interface {
	setParent(Node)
	setPosition(int)
}

type XmlDeclaration struct {
	Version    string
	Encoding   string
	Standalone bool
}

type Document struct {
	*XmlDeclaration
	Children []Node
}

func NewDocument() *Document {
	return new(Document)
}

func NewDocumentFrom(root Node) (*Document, error) {
	if root.Type() != ElementNode {
		return nil, fmt.Errorf("root node should be an element")
	}
	doc := new(Document)
	if err := doc.AppendChild(root); err != nil {
		return nil, err
	}
	return doc, nil
}

func (d *Document) AppendElement(name Name) (Node, error) {
	el := NewElement(name)
	if err := d.AppendChild(el); err != nil {
		return nil, err
	}
	return el, nil
}

func (d *Document) AppendPI(name Name, data string) (Node, error) {
	pi := NewPI(name, data)
	if err := d.AppendChild(pi); err != nil {
		return nil, err
	}
	return pi, nil
}

func (d *Document) AppendText(str string) (Node, error) {
	txt := NewText(str)
	if err := d.AppendChild(txt); err != nil {
		return nil, err
	}
	return txt, nil
}

func (d *Document) AppendComment(str string) (Node, error) {
	cmt := NewComment(str)
	if err := d.AppendChild(cmt); err != nil {
		return nil, err
	}
	return cmt, nil
}

func (d *Document) AppendChild(child Node) error {
	return d.attachChild(child, len(d.Children)+1, false)
}

func (d *Document) PrependChild(child Node) error {
	return d.attachChild(child, 1, true)
}

func (d *Document) ReplaceChild(child, old Node) error {
	if child == old {
		return nil
	}
	if !canAttach(child, d) {
		return fmt.Errorf("child can not be used to replace old one")
	}
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}
	if err := rejectXmlPI(child); err != nil {
		return err
	}

	if old.Parent() != d {
		return fmt.Errorf("parent of old element should be current document")
	}

	if pos := old.Position() - 1; pos >= 0 && pos < len(d.Children) {
		nm, ok := child.(mutableNode)
		if !ok {
			return fmt.Errorf("node can not be attached to parent")
		}
		if r, ok := old.Parent().(DOM); ok {
			err := r.RemoveChild(old)
			if err != nil {
				return err
			}
		}
		if r, ok := child.Parent().(DOM); ok {
			err := r.RemoveChild(child)
			if err != nil {
				return err
			}
		}
		d.Children = slices.Insert(d.Children, pos, child)
		nm.setParent(d)
		nm.setPosition(pos + 1)
	}
	return nil
}

func (d *Document) InsertBefore(child, ref Node) error {
	return nil
}

func (d *Document) InsertAfter(child, ref Node) error {
	return nil
}

func (d *Document) RemoveChild(child Node) error {
	if child == d || child == nil {
		return fmt.Errorf("node can not be removed from itself")
	}
	if child.Parent() != d {
		return fmt.Errorf("parent of child is not current document")
	}
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}
	if pos := child.Position() - 1; pos >= 0 && pos < len(d.Children) {
		nm, ok := child.(mutableNode)
		if !ok {
			return fmt.Errorf("node can not be detached from its parent")
		}
		d.Children = slices.Delete(d.Children, pos, pos+1)
		nm.setParent(nil)
		nm.setPosition(0)
		for i := range d.Children[pos:] {
			x, ok := d.Children[pos+i].(mutableNode)
			if !ok {
				continue
			}
			x.setPosition(pos + i + 1)
		}
	}
	return nil
}

func (d *Document) Count() int {
	return len(d.Children)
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

func (d *Document) attachChild(child Node, pos int, prepend bool) error {
	if !canAttach(child, d) {
		return fmt.Errorf("node can not be appended to document")
	}
	switch child.Type() {
	case ElementNode:
		if _, err := d.Root(); err == nil {
			return fmt.Errorf("root element already set")
		}
	case TextNode:
		t := child.(*Text)
		if strings.TrimFunc(t.Value, IsXMLSpace) != "" {
			return fmt.Errorf("only white space string allowed")
		}
	case CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}

	if err := rejectXmlPI(child); err != nil {
		return err
	}

	nm, ok := child.(mutableNode)
	if !ok {
		return fmt.Errorf("node can not be attached to document")
	}

	if r, ok := child.Parent().(DOM); ok {
		err := r.RemoveChild(child)
		if err != nil {
			return err
		}
	}

	nm.setParent(d)
	nm.setPosition(pos)
	if prepend {
		d.Children = append([]Node{child}, d.Children...)
		for i := range d.Children[pos:] {
			x, ok := d.Children[pos+i].(mutableNode)
			if !ok {
				continue
			}
			x.setPosition(pos + i + 1)
		}
	} else {
		d.Children = append(d.Children, child)
	}
	return nil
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
	el := &Element{
		Name: name,
	}
	if name.Prefix != "" && name.URI != "" {
		el.NS = append(el.NS, name.Namespace)
	}
	return el
}

func (e *Element) Leaf() bool {
	return len(e.Children) == 0
}

func (e *Element) Count() int {
	return len(e.Children)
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
	name.Namespace = e.Namespace
	el := NewElement(name)
	if err := e.AppendChild(el); err != nil {
		return nil, err
	}
	return el, nil
}

func (e *Element) AppendPI(name Name, data string) (Node, error) {
	name.Namespace = e.Namespace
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
	last := e.LastChild()
	if last == nil {
		return e.insertAt(child, 0)
	}
	return e.insertChild(child, last, false)
}

func (e *Element) PrependChild(child Node) error {
	first := e.FirstChild()
	if first == nil {
		return e.insertAt(child, 0)
	}
	return e.insertChild(child, first, true)
}

func (e *Element) RemoveChild(child Node) error {
	if child == e || child == nil {
		return fmt.Errorf("node can not be removed from itself")
	}
	if child.Parent() != e {
		return fmt.Errorf("parent of child is not current element")
	}
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}
	if pos := child.Position() - 1; pos >= 0 && pos < len(e.Children) {
		nm, ok := child.(mutableNode)
		if !ok {
			return fmt.Errorf("node can not be detached from its parent")
		}
		e.Children = slices.Delete(e.Children, pos, pos+1)
		nm.setParent(nil)
		nm.setPosition(0)
		for i := range e.Children[pos:] {
			x, ok := e.Children[pos+i].(mutableNode)
			if !ok {
				continue
			}
			x.setPosition(pos + i + 1)
		}
	}
	return nil
}

func (e *Element) ReplaceChild(child, old Node) error {
	if child == old {
		return nil
	}
	if !canAttach(child, e) {
		return fmt.Errorf("child can not be used to replace old one")
	}
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}

	if err := rejectXmlPI(child); err != nil {
		return err
	}

	if t := child.Type(); t == ElementNode {
		el, ok := child.(*Element)
		if ok {
			err := el.ensureNamespace(e)
			if err != nil {
				return err
			}
		}
	}

	if pos := old.Position() - 1; pos >= 0 && pos < len(e.Children) {
		nm, ok := child.(mutableNode)
		if !ok {
			return fmt.Errorf("node can not be attached to parent")
		}
		if r, ok := old.Parent().(DOM); ok {
			err := r.RemoveChild(old)
			if err != nil {
				return err
			}
		}
		if r, ok := child.Parent().(DOM); ok {
			err := r.RemoveChild(child)
			if err != nil {
				return err
			}
		}
		e.Children = slices.Insert(e.Children, pos, child)
		nm.setParent(e)
		nm.setPosition(pos + 1)
	}
	return nil
}

func (e *Element) InsertBefore(child, ref Node) error {
	return e.insertChild(child, ref, true)
}

func (e *Element) InsertAfter(child, ref Node) error {
	return e.insertChild(child, ref, false)
}

func (e *Element) RegisterNamespace(prefix, uri string) error {
	ok := slices.ContainsFunc(e.NS, func(n Namespace) bool {
		return n.Prefix == prefix
	})
	if ok {
		return fmt.Errorf("%s: namespace already registered", prefix)
	}
	e.NS = append(e.NS, NewNamespace(prefix, uri))
	return nil
}

func (e *Element) RegisterDefaultNamespace(uri string) error {
	return e.RegisterNamespace("", uri)
}

func (e *Element) DefaultNamespace() string {
	return e.NamespaceURI("")
}

func (e *Element) NamespaceURI(prefix string) string {
	ix := slices.IndexFunc(e.NS, func(n Namespace) bool {
		return n.Prefix == prefix
	})
	if ix >= 0 {
		return e.NS[ix].URI
	}
	p, ok := e.parent.(*Element)
	if ok {
		return p.NamespaceURI(prefix)
	}
	return ""
}

func (e *Element) GetAttribute(name string) (*Attribute, error) {
	ix := slices.IndexFunc(e.Attributes, func(a *Attribute) bool {
		return a.Local == name
	})
	if ix < 0 {
		return nil, fmt.Errorf("%s: attribute not defined", name)
	}
	return e.Attributes[ix], nil
}

func (e *Element) AddAttribute(attr *Attribute) error {
	if attr.Local == "xmlns" || (attr.Prefix == "xmlns" && attr.URI != "") {
		return fmt.Errorf("registering namespace via attribute is not allowed")
	}

	if attr.Prefix != "" && attr.URI == "" {
		uri := e.NamespaceURI(attr.Prefix)
		if uri == "" {
			return fmt.Errorf("%s: namespace prefix not defined", e.Prefix)
		}
		attr.URI = uri
	}

	ok := slices.ContainsFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(attr.Name)
	})
	if ok {
		return fmt.Errorf("%s: attribute already defined", attr.QualifiedName())
	}
	attr.setParent(e)
	attr.setPosition(len(e.Attributes) + 1)
	e.Attributes = append(e.Attributes, attr)
	return nil
}

func (e *Element) SetAttribute(name Name, value string) error {
	attr := NewAttribute(name, value)
	return e.AddAttribute(attr)
}

func (e *Element) RemoveAttribute(name Name) error {
	ix := slices.IndexFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(name)
	})
	if ix < 0 {
		return fmt.Errorf("%s: attribute not set", name.QualifiedName())
	}
	e.Attributes[ix].setParent(nil)
	for i := range e.Attributes[ix+1:] {
		e.Attributes[ix+i].setPosition(e.Attributes[ix+i].position - 1)
	}
	e.Attributes = slices.Delete(e.Attributes, ix, 1)
	return nil
}

func (e *Element) ReplaceAttribute(name Name, value string) error {
	if name.Local == "xmlns" || (name.Prefix == "xmlns" && name.URI != "") {
		return fmt.Errorf("registering namespace via attribute is not allowed")
	}

	ix := slices.IndexFunc(e.Attributes, func(a *Attribute) bool {
		return a.Name.Equal(name)
	})
	if ix < 0 {
		return fmt.Errorf("%s: attribute not set", name.QualifiedName())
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

func (e *Element) ensureNamespace(parent *Element) error {
	if e.Prefix == "" && e.URI == "" {
		e.URI = parent.DefaultNamespace()
		return nil
	}
	if e.Prefix != "" && e.URI == "" {
		uri := parent.NamespaceURI(e.Prefix)
		if uri == "" {
			return fmt.Errorf("%s: namespace prefix not defined", e.Prefix)
		}
		e.URI = uri
	}
	return nil
}

func (e *Element) insertAt(child Node, at int) error {
	if !canAttach(child, e) {
		return fmt.Errorf("node can not be appended to itself")
	}
	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}

	if err := rejectXmlPI(child); err != nil {
		return err
	}

	if t := child.Type(); t == ElementNode {
		el, ok := child.(*Element)
		if ok {
			err := el.ensureNamespace(e)
			if err != nil {
				return err
			}
		}
	}

	nm, ok := child.(mutableNode)
	if !ok {
		return fmt.Errorf("node can not be attached to parent")
	}

	if r, ok := child.Parent().(DOM); ok {
		err := r.RemoveChild(child)
		if err != nil {
			return err
		}
	}
	e.Children = slices.Insert(e.Children, at, child)
	nm.setParent(e)
	nm.setPosition(at + 1)
	return nil
}

func (e *Element) insertChild(child, ref Node, before bool) error {
	if child == ref {
		return fmt.Errorf("node can not be insert before/after itself")
	}
	if ref.Parent() != e || ref == e {
		return fmt.Errorf("parent of reference node is not current element")
	}
	if !canAttach(child, e) {
		return fmt.Errorf("child can not be inserted before ref")
	}

	switch child.Type() {
	case ElementNode, TextNode, CommentNode, PINode:
	default:
		return fmt.Errorf("invalid node type")
	}

	if err := rejectXmlPI(child); err != nil {
		return err
	}

	if t := child.Type(); t == ElementNode {
		el, ok := child.(*Element)
		if ok {
			err := el.ensureNamespace(e)
			if err != nil {
				return err
			}
		}
	}

	nm, ok := child.(mutableNode)
	if !ok {
		return fmt.Errorf("node can not be attached to parent")
	}
	if d, ok := child.Parent().(DOM); ok {
		if err := d.RemoveChild(child); err != nil {
			return err
		}
	}
	pos := ref.Position()
	if before {
		e.Children = slices.Insert(e.Children, pos-1, child)
	} else {
		e.Children = slices.Insert(e.Children, pos, child)
	}
	nm.setParent(e)
	nm.setPosition(pos)

	for i := range e.Children[pos:] {
		x, ok := e.Children[pos+i].(mutableNode)
		if !ok {
			continue
		}
		x.setPosition(pos + i + 1)
	}
	return nil
}

// func (e *Element) attachChild(child Node, pos int, prepend bool) error {
// 	if !canAttach(child, e) {
// 		return fmt.Errorf("node can not be appended to itself")
// 	}
// 	switch child.Type() {
// 	case ElementNode, TextNode, CommentNode, PINode:
// 	default:
// 		return fmt.Errorf("invalid node type")
// 	}

// 	if err := rejectXmlPI(child); err != nil {
// 		return err
// 	}

// 	if t := child.Type(); t == ElementNode {
// 		el, ok := child.(*Element)
// 		if ok {
// 			err := el.ensureNamespace(e)
// 			if err != nil {
// 				return err
// 			}
// 		}
// 	}

// 	nm, ok := child.(mutableNode)
// 	if !ok {
// 		return fmt.Errorf("node can not be attached to parent")
// 	}

// 	if r, ok := child.Parent().(DOM); ok {
// 		err := r.RemoveChild(child)
// 		if err != nil {
// 			return err
// 		}
// 	}

// 	nm.setParent(e)
// 	nm.setPosition(pos)
// 	if prepend {
// 		e.Children = append([]Node{child}, e.Children...)
// 		for i := range e.Children[pos:] {
// 			x, ok := e.Children[pos+i].(mutableNode)
// 			if !ok {
// 				continue
// 			}
// 			x.setPosition(pos + i + 1)
// 		}
// 	} else {
// 		e.Children = append(e.Children, child)
// 	}
// 	return nil
// }

func canAttach(child, parent Node) bool {
	if child == nil || parent == nil || child == parent {
		return false
	}
	if hasAncestor(child, parent) || hasAncestor(parent, child) {
		return false
	}
	if hasDescendant(child, parent) || hasDescendant(parent, child) {
		return false
	}
	return true
}

func hasAncestor(child, other Node) bool {
	if child.Parent() == nil {
		return false
	}
	tmp := child
	for {
		if tmp == other {
			return true
		}
		tmp = tmp.Parent()
		if tmp == nil {
			break
		}
	}
	return false
}

func hasDescendant(child, other Node) bool {
	if child == other {
		return true
	}
	ex, ok := child.(interface{ Elements() []*Element })
	if !ok {
		return false
	}
	for _, e := range ex.Elements() {
		if e == other {
			return true
		}
		if ok := hasDescendant(e, other); ok {
			return ok
		}
	}
	return false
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

func rejectXmlPI(node Node) error {
	p, ok := node.(*PI)
	if !ok {
		return nil
	}
	if strings.ToLower(p.Local) == "xml" {
		return fmt.Errorf("xml PI is not allowed")
	}
	return nil
}
