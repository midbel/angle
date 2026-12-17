package xml

import (
	"os"
	"strings"
	"testing"
)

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
