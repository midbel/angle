package xpath

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/midbel/angle/xml"
)

func TestEval(t *testing.T) {
	t.Run("path", testEvalPath)
	t.Run("atomic", testEvalAtomic)
}

type evalTestCase struct {
	Query string
	Want  []string
}

func testEvalPath(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "/library/version",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "/library[1]/version[1]",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "/library/version[@id]",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "/library/version[@id and @id = 'v']",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "/library/version[@id or @id != 'x']",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "/library/version[@id = 'v']",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "/library/version[@id = 'x']",
			Want:  []string{},
		},
		{
			Query: "//version",
			Want: []string{
				"/library[1]/version[1]",
			},
		},
		{
			Query: "//section[@name]",
			Want: []string{
				"/library[1]/section[3]",
				"/library[1]/section[5]",
				"/library[1]/section[7]",
			},
		},
		{
			Query: "/library/section[position() = last()]/book[position() = 1]",
			Want: []string{
				"/library[1]/section[7]/book[1]",
			},
		},
	}
	testEvalNode(t, tests)
}

func testEvalAtomic(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "'foo' || '-' || 'bar'",
			Want:  []string{"foo-bar"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalValue(t *testing.T, tests []evalTestCase) {
	t.Helper()

	doc, err := decodeFile()
	if err != nil {
		t.Errorf("fail to decode sample file: %s", err)
		return
	}
	ctx := NewContext()
	for _, tt := range tests {
		res, err := Find(tt.Query, doc, ctx)
		if err != nil {
			t.Errorf("%s(%s): error while eval query: %s", t.Name(), tt.Query, err)
			continue
		}
		if res.Len() != len(tt.Want) {
			t.Errorf("%s(%s): number of elements mismatched! want %d, got %d", t.Name(), tt.Query, len(tt.Want), res.Len())
			continue
		}
		for i := range res {
			if !res[i].Atomic() {
				t.Errorf("%s(%s): atomic value expected!", t.Name(), tt.Query)
				continue
			}
			got, err := stringify(res[i].Value())
			if err != nil {
				t.Errorf("%s(%s): fail to convert value to string: %s", t.Name(), tt.Query, err)
				continue
			}
			if got != tt.Want[i] {
				t.Errorf("%s(%s): values mismatched! want %s, got %s", t.Name(), tt.Query, tt.Want[i], got)
				continue
			}
		}
	}
}

func testEvalNode(t *testing.T, tests []evalTestCase) {
	t.Helper()

	doc, err := decodeFile()
	if err != nil {
		t.Errorf("fail to decode sample file: %s", err)
		return
	}
	ctx := NewContext()
	for _, tt := range tests {
		res, err := Find(tt.Query, doc, ctx)
		if err != nil {
			t.Errorf("%s(%s): error while eval query: %s", t.Name(), tt.Query, err)
			continue
		}
		if res.Len() != len(tt.Want) {
			t.Errorf("%s(%s): number of elements mismatched! want %d, got %d", t.Name(), tt.Query, len(tt.Want), res.Len())
			continue
		}
		for i := range res {
			if res[i].Atomic() {
				t.Errorf("%s(%s): node expected! got atomic", t.Name(), tt.Query)
				continue
			}
			got := pathFromNode(res[i].Node())
			if got != tt.Want[i] {
				t.Errorf("%s(%s): paths mismatched! want %s, got %s", t.Name(), tt.Query, tt.Want[i], got)
				continue
			}
		}
	}
}

func pathFromNode(node xml.Node) string {
	var str []string
	str = append(str, nodeName(node))
	for {
		tmp := node.Parent()
		if tmp == nil {
			break
		}
		str = append(str, nodeName(tmp))
		node = tmp
	}
	slices.Reverse(str)
	return strings.Join(str, "/")
}

func nodeName(node xml.Node) string {
	var name string
	switch n := node.(type) {
	case *xml.Element:
		name = n.QualifiedName()
	case *xml.PI:
		name = n.QualifiedName()
	case *xml.Attribute:
		name = n.QualifiedName()
	default:
		return ""
	}
	return fmt.Sprintf("%s[%d]", name, node.Position())
}

func decodeFile() (xml.Node, error) {
	r, err := os.Open("testdata/library.xml")
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return xml.Decode(r)
}
