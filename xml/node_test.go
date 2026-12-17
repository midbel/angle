package xml

import (
	"testing"
)

func TestElementDOM(t *testing.T) {
	t.SkipNow()
}

func TestDocumentDOM(t *testing.T) {
	t.Run("build-with-root", testBasicDocumentWithRoot)
	t.Run("build-from-scratch", testBasicDocumentFromScratch)
	t.Run("manipulate", testManipulateDocument)
	t.Run("move-root", testMoveDocumentRoot)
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
		t.Fatalf("doc2 should not have any root - move to doc1")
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
	cmt2 := NewComment("append comment")
	if err := doc.AppendChild(cmt2); err != nil {
		t.Fatalf("fail to append comment")
	}
	if doc.Count() != 3 {
		t.Fatalf("expected document to have 3 children, got %d", doc.Count())
	}
	for i, n := range []Node{cmt1, root, cmt2} {
		pos := n.Position()
		if pos != i+1 {
			t.Errorf("position mismatched! want %d, got %d", i+1, pos)
		}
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
