package xml

import (
	"testing"
)

func TestElementDOM(t *testing.T) {
	t.Run("element-build-simple", testElementBuild)
	t.Run("element-build-attr", testElementAttr)
	t.Run("element-manipulate", testManipulateElement)
	t.Run("element-remove", testRemoveElement)
	t.Run("element-insert-before", testInsertBeforeElement)
	t.Run("element-insert-after", testInsertAfterElement)
}

func testInsertBeforeElement(t *testing.T) {
	root := NewElement(NewName("root"))
	c1, _ := root.AppendElement(NewName("item"))
	c2, _ := root.AppendElement(NewName("item"))
	c3, _ := root.AppendElement(NewName("item"))

	b1 := NewElement(NewName("insert"))
	b2 := NewElement(NewName("insert"))
	b3 := NewElement(NewName("insert"))

	insertElementBefore(t, root, b1, c1, 1)
	insertElementBefore(t, root, b2, c2, 3)
	insertElementBefore(t, root, b3, c3, 5)

	other := NewElement(NewName("other"))
	next, _ := other.AppendElement(NewName("insert"))

	insertElementBefore(t, root, next, b1, 1)
	insertElementBefore(t, root, next, c3, 6)
	insertElementBefore(t, root, next, b1, 1)
}

func testInsertAfterElement(t *testing.T) {
	root := NewElement(NewName("root"))
	c1, _ := root.AppendElement(NewName("item"))
	c2, _ := root.AppendElement(NewName("item"))
	c3, _ := root.AppendElement(NewName("item"))

	a1 := NewElement(NewName("insert"))
	a2 := NewElement(NewName("insert"))
	a3 := NewElement(NewName("insert"))

	insertElementAfter(t, root, a1, c1, 2)
	insertElementAfter(t, root, a2, c2, 4)
	insertElementAfter(t, root, a3, c3, 6)

	other := NewElement(NewName("other"))
	next, _ := other.AppendElement(NewName("insert"))

	insertElementAfter(t, root, next, c1, 2)
	insertElementAfter(t, root, next, a1, 3)
	insertElementAfter(t, root, next, a3, 7)
	insertElementAfter(t, root, next, c3, 6)
}

func insertElementBefore(t *testing.T, root DOM, child, other Node, position int) {
	t.Helper()
	if err := root.InsertBefore(child, other); err != nil {
		t.Fatalf("fail to insert child before other: %s", err)
	}
	if child.Parent() != other.Parent() {
		t.Fatalf("parent nodes mismatched between child and other")
	}
	if got := child.Position(); got != position {
		t.Fatalf("child's position mismatched! want %d, got %d", position, got)
	}
	if got := other.Position(); got != position+1 {
		t.Fatalf("other's position mismatched! want %d, got %d", position, got)
	}
	expectPositions(t, root)
}

func insertElementAfter(t *testing.T, root DOM, child, other Node, position int) {
	t.Helper()
	if err := root.InsertAfter(child, other); err != nil {
		t.Fatalf("fail to insert child before other: %s", err)
	}
	if child.Parent() != other.Parent() {
		t.Fatalf("parent nodes mismatched between child and other")
	}
	if got := child.Position(); got != position {
		t.Fatalf("child's position mismatched! want %d, got %d", position, got)
	}
	if got := other.Position(); got != position-1 {
		t.Fatalf("other's position mismatched! want %d, got %d", position, got)
	}
	expectPositions(t, root)
}

func expectPositions(t *testing.T, root DOM) {
	t.Helper()
	node, ok := root.(*Element)
	if !ok {
		t.Fatalf("DOM is not Element")
	}
	for i, x := range node.Children {
		if x.Parent() != node {
			t.Fatalf("parent node mismatched! want %v, got %v", node, x.Parent())
		}
		if got := x.Position(); got != i+1 {
			t.Fatalf("position mismatched! want %d, got %d", i+1, got)
		}
	}
}

func testManipulateElement(t *testing.T) {
	var (
		r1 = NewElement(NewName("root"))
		r2 = NewElement(NewName("root"))
		ch = NewElement(NewName("item"))
	)
	if err := r1.AppendChild(ch); err != nil {
		t.Fatalf("fail to append child to root1")
	}
	if r1.Count() != 1 {
		t.Fatalf("root1 should have one child")
	}
	if r2.Count() != 0 {
		t.Fatalf("root2 should not have any children")
	}
	if ch.Parent() != r1 {
		t.Fatalf("parent of child mismatch! root1 expected")
	}

	if err := r2.AppendChild(ch); err != nil {
		t.Fatalf("fail to append child to root2")
	}
	if r1.Count() != 0 {
		t.Fatalf("root1 should not have any children")
	}
	if r2.Count() != 1 {
		t.Fatalf("root2 should have one child")
	}
	if ch.Parent() != r2 {
		t.Fatalf("parent of child mismatch! root2 expected")
	}

	last := NewElement(NewName("item"))
	if err := r2.ReplaceChild(last, ch); err != nil {
		t.Fatalf("error replacing child: %s", err)
	}
	if r2.Count() != 1 {
		t.Fatalf("root2 should have one child")
	}
	if last.Parent() != r2 {
		t.Fatalf("parent of last mismatch! root2 expected")
	}
	if ch.Parent() != nil {
		t.Fatalf("parent of child mismatch! none expected")
	}
}

func testRemoveElement(t *testing.T) {
	root := NewElement(NewName("root"))

	txt, err := root.AppendText("text")
	if err != nil {
		t.Fatalf("fail to append text element")
	}
	cmt, err := root.AppendComment("comment")
	if err != nil {
		t.Fatalf("fail to append comment element")
	}
	pi, err := root.AppendPI(NewName("test"), "version=\"1.0\"")
	if err != nil {
		t.Fatalf("fail to remove element")
	}
	total := root.Count()
	for _, el := range []Node{txt, cmt, pi} {
		if err := root.RemoveChild(el); err != nil {
			t.Fatalf("error removing element: %s", err)
		}
		if el.Parent() != nil {
			t.Fatalf("expected parent of element ot be nil")
		}
		total--
		if count := root.Count(); count != total {
			t.Fatalf("count mismatched! want %d, got %d", total, count)
		}
	}
}

func testElementAttr(t *testing.T) {
	var (
		root = NewElement(NewName("root"))
		attr = NewAttribute(NewName("test"), "foobar")
	)
	if err := root.AddAttribute(attr); err != nil {
		t.Fatalf("error adding attribute %s: %s", attr, err)
	}
	if err := root.AddAttribute(attr); err == nil {
		t.Fatalf("duplicate attribute not allowed but no error return")
	}
	if err := root.SetAttribute(NewName("test"), "foobar"); err == nil {
		t.Fatalf("duplicate attribute not allowed but no error return")
	}
	if err := root.SetAttribute(NewName("id"), "foobar"); err != nil {
		t.Fatalf("error adding attribute id: %s", err)
	}
	if err := root.ReplaceAttribute(NewName("id"), "quz"); err != nil {
		t.Fatalf("error replacing attribute id: %s", err)
	}
	if err := root.ReplaceAttribute(NewName("x"), "quz"); err == nil {
		t.Fatalf("no error when replacing non existent attribute")
	}
	if err := root.RemoveAttribute(NewName("test")); err != nil {
		t.Fatalf("error removing attribute test: %s", err)
	}
	if err := root.RemoveAttribute(NewName("test")); err == nil {
		t.Fatalf("no error removing non existent attribute")
	}
}

func testElementBuild(t *testing.T) {
	root := NewElement(NewName("root"))

	var (
		ch1 = NewElement(NewName("item"))
		ch2 = NewElement(NewName("item"))
		ch3 = NewElement(NewName("item"))
	)
	if _, err := ch1.AppendText("foo"); err != nil {
		t.Fatalf("fail to append text to first child: %s", err)
	}
	if _, err := ch1.AppendComment("this is a comment"); err != nil {
		t.Fatalf("fail to append comment to first child: %s", err)
	}
	if ch1.Count() != 2 {
		t.Fatalf("count children mismatched! want 2, got %d", ch1.Count())
	}
	if _, err := ch2.AppendText("bar"); err != nil {
		t.Fatalf("fail to append text to second child: %s", err)
	}

	if err := root.AppendChild(ch1); err != nil {
		t.Fatalf("error appending first child: %s", err)
	}
	if ch1.Parent() != root {
		t.Fatalf("parent of first child mismatched! should be root")
	}
	if ch1.Position() != 1 {
		t.Fatalf("position of first child mismatched! want 1 got %d", ch1.Position())
	}

	if err := root.AppendChild(ch2); err != nil {
		t.Fatalf("error appending second child: %s", err)
	}
	if ch2.Parent() != root {
		t.Fatalf("parent of second child mismatched! should be root")
	}
	if ch2.Position() != 2 {
		t.Fatalf("position of second child mismatched! want 2 got %d", ch2.Position())
	}

	if err := root.PrependChild(ch3); err != nil {
		t.Fatalf("error prepending third child: %s", err)
	}
	if ch3.Parent() != root {
		t.Fatalf("parent of third child mismatched! should be root")
	}
	if ch3.Position() != 1 {
		t.Fatalf("position of third child mismatched! want 1, got %d", ch3.Position())
	}
	if ch1.Position() != 2 {
		t.Fatalf("position of first child mismatched after prepend! want 2 got %d", ch1.Position())
	}
	if ch2.Position() != 3 {
		t.Fatalf("position of second child mismatched after prepend! want 3 got %d", ch2.Position())
	}
}

func TestDocumentDOM(t *testing.T) {
	t.Run("build-with-root", testBasicDocumentWithRoot)
	t.Run("build-from-scratch", testBasicDocumentFromScratch)
	t.Run("manipulate", testManipulateDocument)
	t.Run("move-root", testMoveDocumentRoot)
	t.Run("remove-root", testRemoveDocumentRoot)
}

func testRemoveDocumentRoot(t *testing.T) {
	root := NewElement(NewName("root"))

	doc, err := NewDocumentFrom(root)
	if err != nil {
		t.Fatalf("fail to create new document: %s", err)
	}
	txt, err := doc.AppendText("")
	if err != nil {
		t.Fatalf("fail to append text node to document")
	}
	if txt.Position() != 2 {
		t.Fatalf("position of text expected to be 2, got %d", txt.Position())
	}
	if _, err := doc.AppendText("oups"); err == nil {
		t.Fatalf("append non blank test should be forbidden")
	}
	if err := doc.RemoveChild(root); err != nil {
		t.Fatalf("fail to remove root element")
	}
	if doc.Count() != 1 {
		t.Fatalf("only one element expected in document")
	}
	if _, err := doc.Root(); err == nil {
		t.Fatalf("no root set - error should be returned")
	}
	if txt.Position() != 1 {
		t.Fatalf("position of text expected to be 1, got %d", txt.Position())
	}

	if err := doc.PrependChild(root); err != nil {
		t.Fatalf("fail to prepend root to document")
	}
	if root.Parent() != doc {
		t.Fatalf("root parent should be document")
	}
}

func testMoveDocumentRoot(t *testing.T) {
	var (
		r1 = NewElement(NewName("root1"))
		r2 = NewElement(NewName("root2"))
	)
	doc1, err := NewDocumentFrom(r1)
	if err != nil {
		t.Fatalf("fail to create first document: %s", err)
	}
	doc2, err := NewDocumentFrom(r2)
	if err != nil {
		t.Fatalf("fail to create second document: %s", err)
	}

	if err := doc1.ReplaceChild(r2, r1); err != nil {
		t.Fatalf("fail to replace root from doc1")
	}
	if r1.Parent() != nil {
		t.Fatalf("parent of old root should be nil")
	}
	if _, err := doc2.Root(); err == nil {
		t.Fatalf("doc2 should not have any root after replace")
	}
	if doc2.Count() != 0 {
		t.Fatalf("doc2 should not have any children")
	}
	if r2.Parent() != doc1 {
		t.Fatalf("parent of r2 should be doc1")
	}
	if r2.Position() != 1 {
		t.Fatalf("position of r2 should be 1, got %d", r2.Position())
	}
	if doc1.Count() != 1 {
		t.Fatalf("number of children of doc1 expected to be 1, got %d", doc1.Count())
	}
	if r, err := doc1.Root(); err != nil || r != r2 {
		t.Fatalf("root of doc is not the one expected")
	}
}

func testManipulateDocument(t *testing.T) {
	doc := NewDocument()
	root, err := doc.AppendElement(NewName("root"))
	if err != nil {
		t.Fatalf("fail to append root element")
	}
	if root.Position() != 1 {
		t.Fatalf("expected position of root element ot be 1, got %d", root.Position())
	}

	cmt1 := NewComment("prepend comment")
	if err := doc.PrependChild(cmt1); err != nil {
		t.Fatalf("fail to prepend comment in document")
	}
	if p := cmt1.Position(); p != 1 {
		t.Fatalf("position of first comment should be 1, got %d", p)
	}
	if p := root.Position(); p != 2 {
		t.Fatalf("root position should be 2, got %d", p)
	}
	cmt2 := NewComment("append comment")
	if err := doc.AppendChild(cmt2); err != nil {
		t.Fatalf("fail to append comment")
	}
	if p := cmt2.Position(); p != 3 {
		t.Fatalf("position of first comment should be 3, got %d", p)
	}
	if doc.Count() != 3 {
		t.Fatalf("expected document to have 3 children, got %d", doc.Count())
	}
}

func testBasicDocumentFromScratch(t *testing.T) {
	doc := NewDocument()
	if _, err := doc.AppendPI(NewName("xml"), "version=1"); err == nil {
		t.Fatalf("xml PI should not be allowed")
	}
	if _, err := doc.AppendComment("this is a comment"); err != nil {
		t.Fatalf("fail to add comment to document: %s", err)
	}
	if _, err := doc.Root(); err == nil {
		t.Fatalf("no root set but one return")
	}

	root := NewElement(NewName("root"))
	if err := doc.AppendChild(root); err != nil {
		t.Fatalf("fail to append root to document: %s", err)
	}
	pos := root.Position()

	elem := NewElement(NewName("elem"))
	if err := doc.AppendChild(elem); err == nil {
		t.Fatalf("document can have only one root element")
	}

	fake := NewElement(NewName("fake"))
	if err := doc.PrependChild(fake); err == nil {
		t.Fatalf("document can have only one root element")
	}

	if err := doc.ReplaceChild(elem, root); err != nil {
		t.Fatalf("fail to replace root element: %s", err)
	}
	if root.Parent() != nil {
		t.Fatalf("old root element should not have a parent")
	}
	if root.Position() != 0 {
		t.Fatalf("old root element should be set to 0, got %d", root.Position())
	}
	rt, err := doc.Root()
	if err != nil {
		t.Fatalf("fail to retrieve root element from document: %s", err)
	}
	if rt != elem {
		t.Fatalf("root element is not element")
	}
	if elem.Position() != pos {
		t.Fatalf("position of new root should position of old root: want %d vs got %d", pos, elem.Position())
	}
}

func testBasicDocumentWithRoot(t *testing.T) {
	root := NewElement(NewName("root"))

	child1, err := root.AppendElement(NewName("child"))
	if err != nil {
		t.Fatalf("fail to append first child: %s", err)
	}
	if _, err := child1.(*Element).AppendText("foo"); err != nil {
		t.Fatalf("fail to append text to second child: %s", err)
	}

	child2, err := root.AppendElement(NewName("child"))
	if err != nil {
		t.Fatalf("fail to append second child: %s", err)
	}
	if _, err := child2.(*Element).AppendText("bar"); err != nil {
		t.Fatalf("fail to append text to second child: %s", err)
	}

	doc, err := NewDocumentFrom(root)
	if err != nil {
		t.Fatalf("fail to create new document: %s", err)
	}
	r, err := doc.Root()
	if err != nil {
		t.Fatalf("fail to retrieve root from document")
	}
	if r != root {
		t.Fatalf("root mismatched")
	}
	if root.Parent() != doc {
		t.Fatalf("parent of root element is not document")
	}
	if root.Position() != 1 {
		t.Fatalf("expected root position to be 1, got %d", root.Position())
	}
}

type documentTestCase struct {
	Name  string
	Want  string
	Build func(*testing.T) (*Document, error)
}

func TestBuildDocument(t *testing.T) {
	tests := []documentTestCase{
		{
			Name: "root-only",
			Build: func(t *testing.T) (*Document, error) {
				root := NewElement(NewName("root"))
				return NewDocumentFrom(root)
			},
			Want: "<root/>",
		},
		{
			Name: "simple",
			Build: func(t *testing.T) (*Document, error) {
				root := NewElement(NewName("root"))
				child := NewElement(NewName("child"))
				mustAppendText(t, child, "angle")
				mustAppendChild(t, root, child)
				return NewDocumentFrom(root)
			},
			Want: `<root><child>angle</child></root>`,
		},
		{
			Name: "namespaces",
			Build: func(t *testing.T) (*Document, error) {
				root := NewElement(NewName("root"))
				mustAppendNS(t, root, "", "urn:default")
				mustAppendNS(t, root, "a", "urn:angle")

				child := NewElement(NewQualifiedName("child", "a", ""))
				mustAppendText(t, child, "angle")
				mustAppendChild(t, root, child)
				return NewDocumentFrom(root)
			},
			Want: `<root xmlns="urn:default" xmlns:a="urn:angle"><a:child>angle</a:child></root>`,
		},
		{
			Name: "attribute",
			Build: func(t *testing.T) (*Document, error) {
				root := NewElement(NewName("root"))
				mustAppendAttr(t, root, NewName("lang"), "en")

				child := NewElement(NewName("child"))
				mustAppendAttr(t, child, NewName("id"), "c1")

				mustAppendText(t, child, "angle")
				mustAppendChild(t, root, child)
				return NewDocumentFrom(root)
			},
			Want: `<root lang="en"><child id="c1">angle</child></root>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			doc, err := tt.Build(t)
			if err != nil {
				t.Errorf("fail to build document: %s", err)
				return
			}
			got := writeDocument(t, doc)
			if got != tt.Want {
				t.Errorf("document mismatched! want %s, got %s", tt.Want, got)
			}
		})
	}
}

func mustAppendText(t *testing.T, el *Element, text string) {
	t.Helper()
	if _, err := el.AppendText(text); err != nil {
		t.Fatalf("fail to append text to %s: %s", el.Name, err)
	}
}

func mustAppendChild(t *testing.T, el, child *Element) {
	t.Helper()
	if err := el.AppendChild(child); err != nil {
		t.Fatalf("fail to append child to %s: %s", el.Name, err)
	}
}

func mustAppendAttr(t *testing.T, el *Element, name Name, value string) {
	t.Helper()
	if err := el.SetAttribute(name, value); err != nil {
		t.Fatalf("fail to add attribute to %s: %s", el.Name, err)
	}
}

func mustAppendNS(t *testing.T, el *Element, prefix, uri string) {
	t.Helper()
	if err := el.RegisterNamespace(prefix, uri); err != nil {
		t.Fatalf("fail to register namespace to %s: %s", el.Name, err)
	}
}
