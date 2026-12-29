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
	<!-- others -->
	<lang id="b3">
		<name>xml</name>
		<star>4</star>
	</lang>
</languages>
`

func TestDispatchText(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{
			"", "", "", "",
			"go", "", "5", "",
			"", "",
			"js", "", "4", "",
			"", "", "",
			"xml", "", "4",
			"", "", "",
		}
	)
	rs.OnText(func(_ *Reader, _ Path, txt xml.Text) (Result, error) {
		str := strings.TrimSpace(txt.Value)
		got = append(got, str)
		return Ok, nil
	})
	if err := rs.Read(strings.NewReader(doc)); err != nil {
		t.Fatalf("error reading document! %s", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("text mismatched! want %q, got %q", want, got)
	}
}

func TestDispatchComment(t *testing.T) {
	t.Run("full-comments", func(t *testing.T) {
		var (
			rs   = New()
			got  []string
			want = []string{
				" language preference ",
				" others ",
			}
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
	})
	t.Run("single-comments", func(t *testing.T) {
		var (
			rs   = New()
			got  []string
			want = []string{" language preference "}
		)
		rs.OnCommentOnce(func(_ *Reader, _ Path, cmt xml.Comment) (Result, error) {
			got = append(got, cmt.Value)
			return Ok, nil
		})
		if err := rs.Read(strings.NewReader(doc)); err != nil {
			t.Fatalf("error reading document! %s", err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("comment mismatched! want %v, got %v", want, got)
		}
	})
}

func TestDispatchPath(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{"b1", "go", "b2", "js", "b3", "xml"}
	)
	rs.OnOpenPath("/languages/lang/name", func(xs *Reader, _ Path, el xml.Element) (Result, error) {
		id, err := el.GetAttribute("id")
		if err != nil {
			return Ok, err
		}
		got = append(got, id.Value)

		xs.OnTextOnce(func(_ *Reader, _ Path, t xml.Text) (Result, error) {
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
