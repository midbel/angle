package xml

import (
	"os"
	"testing"
)

func TestParseValidDocuments(t *testing.T) {
	files := []string{
		"testdata/simple.xml",
		"testdata/namespaces.xml",
		"testdata/pi.xml",
		"testdata/mix.xml",
	}
	for _, f := range files {
		_, err := loadDocument(f)
		if err != nil {
			t.Errorf("%s: fail to load document: %s", f, err)
		}
	}
}

func loadDocument(file string) (*Document, error) {
	r, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	return Decode(r)
}
