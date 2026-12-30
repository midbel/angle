package dispatch

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/midbel/angle/xml"
)

const doc = `<?xml version="1.0"?>
<languages>
	<version />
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

func TestDispatchWithNS(t *testing.T) {
	t.Run("no-prefix", func(t *testing.T) {
		var (
			rs   = New()
			got  []string
			want []string
			doc  = `<?xml version="1.0"?><root xmlns="urn:midbel"><version>1</version></root>`
		)
		rs.OnOpenPath("/root/version", func(_ *Reader, _ Path, el xml.Element) (Result, error) {
			got = append(got, "version")
			return Ok, nil
		})
		if err := rs.Read(strings.NewReader(doc)); err != nil {
			t.Fatalf("error reading document! %s", err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("1. results mismatched! want %v, got %v", want, got)
		}

		rs.SetDefaultNamespace("urn:midbel")
		rs.OnOpenPath("/root/version", func(_ *Reader, _ Path, el xml.Element) (Result, error) {
			got = append(got, "version")
			return Ok, nil
		})
		want = append(want, "version")
		if err := rs.Read(strings.NewReader(doc)); err != nil {
			t.Fatalf("error reading document! %s", err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("2. results mismatched! want %v, got %v", want, got)
		}
	})
	t.Run("with-prefix", func(t *testing.T) {
		var (
			rs   = New()
			got  []string
			want []string
			doc  = `<?xml version="1.0"?><x:root xmlns:x="urn:midbel"><x:version>1</x:version></x:root>`
		)
		rs.OnOpenPath("/x:root/x:version", func(_ *Reader, _ Path, el xml.Element) (Result, error) {
			got = append(got, "version")
			return Ok, nil
		})
		if err := rs.Read(strings.NewReader(doc)); err != nil {
			t.Fatalf("error reading document! %s", err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("1. results mismatched! want %v, got %v", want, got)
		}

		rs.RegisterNS("x", "urn:midbel")
		rs.OnOpenPath("/x:root/x:version", func(_ *Reader, _ Path, el xml.Element) (Result, error) {
			got = append(got, "version")
			return Ok, nil
		})
		want = append(want, "version")
		if err := rs.Read(strings.NewReader(doc)); err != nil {
			t.Fatalf("error reading document! %s", err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("2. results mismatched! want %v, got %v", want, got)
		}
	})
}

func TestDispatchText(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{
			"", "", "", "", "",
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

func TestDispatchType(t *testing.T) {
	t.Run("comments", func(t *testing.T) {
		var (
			rs   = New()
			got  []xml.NodeType
			want = []xml.NodeType{
				xml.CommentNode,
				xml.CommentNode,
			}
		)
		rs.OnType(xml.CommentNode, func(_ *Reader, _ Path, node xml.Node) (Result, error) {
			if node.Type() != xml.CommentNode {
				return Ok, fmt.Errorf("comment expected")
			}
			got = append(got, node.Type())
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
	t.Run("path-all", func(t *testing.T) {
		var (
			rs   = New()
			got  []string
			want = []string{"go", "js", "xml"}
		)
		rs.OnOpenPath("/languages/lang/name", func(xs *Reader, _ Path, el xml.Element) (Result, error) {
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
	})
	t.Run("path-once", func(t *testing.T) {
		var (
			rs   = New()
			got  []string
			want = []string{"go"}
		)
		rs.OnOpenPathOnce("/languages/lang/name", func(xs *Reader, _ Path, el xml.Element) (Result, error) {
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
	})
}

func TestDispatchElemAny(t *testing.T) {
	var (
		rs   = New()
		got  []string
		want = []string{
			"open:languages",
			"open:version",
			"close:version",
			"open:lang",
			"open:name",
			"close:name",
			"open:star",
			"close:star",
			"close:lang",
			"open:lang",
			"open:name",
			"close:name",
			"open:star",
			"close:star",
			"close:lang",
			"open:lang",
			"open:name",
			"close:name",
			"open:star",
			"close:star",
			"close:lang",
			"close:languages",
		}
	)
	rs.OnOpenAny(func(_ *Reader, _ Path, el xml.Element) (Result, error) {
		got = append(got, "open:"+el.Local)
		return Ok, nil
	})
	rs.OnCloseAny(func(_ *Reader, _ Path, el xml.Element) (Result, error) {
		got = append(got, "close:"+el.Local)
		return Ok, nil
	})
	if err := rs.Read(strings.NewReader(doc)); err != nil {
		t.Fatalf("error reading document! %s", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("results mismatched! want %v, got %v", want, got)
	}
}

func TestDispatchElemOpen(t *testing.T) {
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
