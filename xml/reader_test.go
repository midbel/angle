package xml

import (
	"os"
	"strings"
	"testing"
)

type documentTestCase struct {
	Name  string
	Want  string
	Build func(*testing.T) *Document
}

func TestBuildDocument(t *testing.T) {
	tests := []documentTestCase{
		{
			Name: "root-only",
			Build: func(t *testing.T) *Document {
				root := NewElement(NewName("root"))
				return NewDocument(root)
			},
			Want: "<root/>",
		},
		{
			Name: "simple",
			Build: func(t *testing.T) *Document {
				root := NewElement(NewName("root"))
				child := NewElement(NewName("child"))
				mustAppendText(t, child, "angle")
				mustAppendChild(t, root, child)
				return NewDocument(root)
			},
			Want: `<root><child>angle</child></root>`,
		},
		{
			Name: "namespaces",
			Build: func(t *testing.T) *Document {
				root := NewElement(NewName("root"))
				mustAppendNS(t, root, "", "urn:default")
				mustAppendNS(t, root, "a", "urn:angle")

				child := NewElement(NewQualifiedName("child", "a", ""))
				mustAppendText(t, child, "angle")
				mustAppendChild(t, root, child)
				return NewDocument(root)
			},
			Want: `<root xmlns="urn:default" xmlns:a="urn:angle"><a:child>angle</a:child></root>`,
		},
		{
			Name: "attribute",
			Build: func(t *testing.T) *Document {
				root := NewElement(NewName("root"))
				mustAppendAttr(t, root, NewName("lang"), "en")

				child := NewElement(NewName("child"))
				mustAppendAttr(t, child, NewName("id"), "c1")

				mustAppendText(t, child, "angle")
				mustAppendChild(t, root, child)
				return NewDocument(root)
			},
			Want: `<root lang="en"><child id="c1">angle</child></root>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			doc := tt.Build(t)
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

func TestParseValidDocuments(t *testing.T) {
	files := []string{
		"testdata/simple.xml",
		"testdata/namespaces.xml",
		"testdata/pi.xml",
		"testdata/mix.xml",
		"testdata/library.xml",
	}
	for _, f := range files {
		loadDocument(t, f)
	}
}

func writeDocument(t *testing.T, doc *Document) string {
	t.Helper()
	var (
		str strings.Builder
		e   = NewEncoder(&str)
	)
	e.SetCompact(true)
	if err := e.Encode(doc); err != nil {
		t.Fatalf("fail to encode document: %s", err)
	}
	return str.String()
}

func loadDocument(t *testing.T, file string) *Document {
	t.Helper()

	r, err := os.Open(file)
	if err != nil {
		t.Fatalf("fail to open file %s: %s", file, err)
		return nil
	}
	defer r.Close()

	doc, err := Decode(r)
	if err != nil {
		t.Fatalf("fail to decode document: %s", err)
		return nil
	}
	return doc
}
