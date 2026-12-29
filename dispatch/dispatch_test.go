package dispatch

import (
	"slices"
	"strings"
	"testing"

	"github.com/midbel/angle/xml"
)

const doc = `<?xml version="1.0"?>
<languages>
	<!-- language preference -->
	<lang id="b1">
		<name>go</name>
		<star>5</star>
	</lang>
	<lang id="b2">
		<name>js</name>
		<star>4</star>
	</lang>
	<lang id="b3">
		<name>xml</name>
		<star>4</star>
	</lang>
</languages>
`

func TestDispatchComment(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{" language preference "}
	)
	rs.OnComment(func(_ *Reader, _ Path, cmt xml.Comment) (Result, error) {
		got = append(got, cmt.Value)
		return Ok, nil
	})
	if err := rs.Read(strings.NewReader(doc)); err != nil {
		t.Fatalf("error reading document! %s", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("comment mismatched! want %v, got %v", want, got)
	}
}

func TestDispatchPath(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{"b1", "go", "b2", "js", "b3", "xml"}
	)
	rs.OnOpenPath("/languages/lang/name", func(rs *Reader, _ Path, el xml.Element) (Result, error) {
		id, err := el.GetAttribute("id")
		if err != nil {
			return Ok, err
		}
		got = append(got, id.Value)

		rs.OnTextOnce(func(_ *Reader, _ Path, t xml.Text) (Result, error) {
			got = append(got, t.Value)
			return Ok, nil
		})

		return Ok, nil
	})
	if err := rs.Read(strings.NewReader(doc)); err != nil {
		t.Fatalf("error reading document! %s", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("results mismatched! want %v, got %v", want, got)
	}
}

func TestDispatchElement(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{"b1", "b2", "b3"}
	)
	rs.OnOpen(xml.NewName("lang"), func(_ *Reader, _ Path, el xml.Element) (Result, error) {
		id, err := el.GetAttribute("id")
		if err != nil {
			return Ok, err
		}
		got = append(got, id.Value)
		return Ok, nil
	})
	if err := rs.Read(strings.NewReader(doc)); err != nil {
		t.Fatalf("error reading document! %s", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("results mismatched! want %v, got %v", want, got)
	}
}
