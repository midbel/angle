package xml

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestEncodeDocument(t *testing.T) {
	tests := []struct {
		File    string
		Compact bool
	}{
		{
			File: "testdata/library.xml",
		},
	}
	for _, tt := range tests {
		doc, want := readDocument(t, tt.File)

		got := writeDocument(t, doc)
		if want != got {
			t.Errorf("written document mismatched!")
		}
	}
}

func readDocument(t *testing.T, file string) (*Document, string) {
	t.Helper()

	r, err := os.Open(file)
	if err != nil {
		t.Fatalf("fail to open file %s: %s", file, err)
		return nil, ""
	}
	defer r.Close()

	var buf strings.Builder

	doc, err := Decode(io.TeeReader(r, &buf))
	if err != nil {
		t.Fatalf("fail to decode document: %s", err)
		return nil, ""
	}
	return doc, buf.String()
}
