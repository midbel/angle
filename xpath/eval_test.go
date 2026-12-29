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
	t.Run("path-simple", testEvalPathSimple)
	t.Run("path-set", testEvalPathSet)
	t.Run("path-position", testEvalPathPosition)
	t.Run("path-predicate", testEvalPathPredicate)
	t.Run("path-variables", testEvalPathVariables)
	t.Run("path-namespaces", testEvalPathNamespaces)
	t.Run("path-axis", testEvalPathAxis)
	t.Run("path-let", testEvalLet)
	t.Run("path-quantified", testEvalQuantified)
	t.Run("path-conditional", testEvalConditional)
	t.Run("path-loop", testEvalLoop)
	t.Run("binary-unary-atomic", testEvalAtomic)
	t.Run("string-functions", testEvalStringFunctionCall)
	t.Run("boolean-functions", testEvalBoolFunctionCall)
	t.Run("number-functions", testEvalNumberFunctionCall)
	t.Run("sequence-functions", testEvalSequenceFunctionCall)
	t.Run("node-functions", testEvalNodeFunctionCall)
}

type evalTestCase struct {
	Query string
	Want  []string
}

func testEvalLet(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "let $a := 0 return 42",
			Want:  []string{"42"},
		},
		{
			Query: "let $a := \"foobar\" return $a",
			Want:  []string{"foobar"},
		},
		{
			Query: "let $a := 42 return $a",
			Want:  []string{"42"},
		},
		{
			Query: "let $a := (42, 0) return $a",
			Want:  []string{"42", "0"},
		},
		{
			Query: "let $a := 42, $b := $a div 2 return $b * 2",
			Want:  []string{"42"},
		},
		{
			Query: "let $a := (42, 0), $b := ($a, 10) return $b",
			Want:  []string{"42", "0", "10"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalQuantified(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "some $a in (1, 2, 3) satisfies $a = 2",
			Want:  []string{"true"},
		},
		{
			Query: "some $a in (1, 2, 3), $b in (2) satisfies $a * $b = 2",
			Want:  []string{"true"},
		},
		{
			Query: "some $a in (1, 2), $b in (10, 20) satisfies $a + $b = 22",
			Want:  []string{"true"},
		},
		{
			Query: "some $a in (1, 2), $b in (10, 20) satisfies $a + $b = 100",
			Want:  []string{"false"},
		},
		{
			Query: "some $a in (1, 2, 3) satisfies $a = 4",
			Want:  []string{"false"},
		},
		{
			Query: "some $a in () satisfies $a = 1",
			Want:  []string{"false"},
		},
		{
			Query: "some $a in (1, 2), $b in () satisfies $a + $b > 0",
			Want:  []string{"false"},
		},
		{
			Query: "every $a in (1, 2, 3) satisfies $a > 0",
			Want:  []string{"true"},
		},
		{
			Query: "every $a in (1, 2, 3) satisfies $a > 1",
			Want:  []string{"false"},
		},
		{
			Query: "every $a in (1, 2), $b in (10, 20) satisfies $a + $b > 0",
			Want:  []string{"true"},
		},
		{
			Query: "every $a in (1, 2), $b in (10, 20) satisfies $a + $b < 0",
			Want:  []string{"false"},
		},
		{
			Query: "every $a in () satisfies $a = 1",
			Want:  []string{"true"},
		},
		{
			Query: "every $a in (1, 2), $b in () satisfies $a + $b > 0",
			Want:  []string{"true"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalConditional(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "let $a := 42 return if ($a > 0) then 42 else 0",
			Want:  []string{"42"},
		},
		{
			Query: "let $a := 0 return if ($a > 0) then 42 else 0",
			Want:  []string{"0"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalLoop(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "for $a in (1, 2, 3) return $a",
			Want:  []string{"1", "2", "3"},
		},
		{
			Query: "for $a in (1, 2, 3), $b in (10, 20) return $a + $b",
			Want:  []string{"11", "21", "12", "22", "13", "23"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalPathSimple(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "/library/version",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
		{
			Query: "//version",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
	}
	testEvalNode(t, tests)
}

func testEvalPathNamespaces(t *testing.T) {
	t.SkipNow()
}

func testEvalPathAxis(t *testing.T) {
	t.SkipNow()
}

func testEvalPathSet(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "/library/section[name = 'go']/book[1] union //book[@id = 'b1']",
			Want: []string{
				"/library[3]/section[4]/book[2]",
			},
		},
		{
			Query: "/library/section[name = 'go']/book[1] | //book[@id = 'b1']",
			Want: []string{
				"/library[3]/section[4]/book[2]",
			},
		},
		{
			Query: "//book[./tags/tag = 'programming'] intersect //book[./year = 2015]",
			Want: []string{
				"/library[3]/section[4]/book[2]",
			},
		},
		{
			Query: "//book[./tags/tag = 'programming'] intersect /library/section[@name = 'go']/book",
			Want: []string{
				"/library[3]/section[4]/book[2]",
			},
		},
		{
			Query: "/library/section[@name = 'go']/book except //book[./tags/tag = 'programming']",
			Want: []string{
				"/library[3]/section[4]/book[4]",
				"/library[3]/section[4]/book[6]",
			},
		},
	}
	testEvalNode(t, tests)
}

func testEvalPathPosition(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "/library[1]/version[1]",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
	}
	testEvalNode(t, tests)
}

func testEvalPathVariables(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "/library/version[@id and @id = $myVersion]",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
		{
			Query: "//year[. = $myYear]/..",
			Want: []string{
				"/library[3]/section[4]/book[2]",
			},
		},
	}
	testEvalNode(t, tests)
}

func testEvalPathPredicate(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "/library/version[@id]",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
		{
			Query: "/library/version[@id and @id = 'v']",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
		{
			Query: "/library/version[@id or @id != 'x']",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
		{
			Query: "/library/version[@id = 'v']",
			Want: []string{
				"/library[3]/version[2]",
			},
		},
		{
			Query: "/library/version[@id = 'x']",
			Want:  []string{},
		},
		{
			Query: "//section[@name]",
			Want: []string{
				"/library[3]/section[4]",
				"/library[3]/section[6]",
				"/library[3]/section[8]",
			},
		},
		{
			Query: "/library/section[position() = last()]/book[position() = 1]",
			Want: []string{
				"/library[3]/section[8]/book[2]",
			},
		},
		{
			Query: "//book[@price >= 1000]",
			Want:  []string{},
		},
		{
			Query: "//book[@price < 100]",
			Want: []string{
				"/library[3]/section[4]/book[2]",
				"/library[3]/section[4]/book[4]",
				"/library[3]/section[4]/book[6]",
				"/library[3]/section[6]/book[2]",
				"/library[3]/section[6]/book[4]",
				"/library[3]/section[6]/book[6]",
				"/library[3]/section[8]/book[2]",
				"/library[3]/section[8]/book[4]",
			},
		},
		{
			Query: "//book[(./rating >= 4.8 and ./rating <= 4.9) or ./tag = 'data']",
			Want: []string{
				"/library[3]/section[4]/book[2]",
				"/library[3]/section[6]/book[2]",
				"/library[3]/section[8]/book[4]",
			},
		},
		{
			Query: "(/library/section[@name = 'go']/book[1], /library/section[1]/book[1])",
			Want: []string{
				"/library[3]/section[4]/book[2]",
				"/library[3]/section[4]/book[2]",
			},
		},
		{
			Query: "//book[@stock - 1 < 0]",
			Want: []string{
				"/library[3]/section[4]/book[6]",
				"/library[3]/section[8]/book[4]",
			},
		},
		{
			Query: "//book[@stock + 1 = 1]",
			Want: []string{
				"/library[3]/section[4]/book[6]",
				"/library[3]/section[8]/book[4]",
			},
		},
		{
			Query: "//year[. = 2015]/..",
			Want: []string{
				"/library[3]/section[4]/book[2]",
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
		{
			Query: "1*10",
			Want:  []string{"10"},
		},
		{
			Query: "10 div 1",
			Want:  []string{"10"},
		},
		{
			Query: "10 mod 1",
			Want:  []string{"0"},
		},
		{
			Query: "10 > 1",
			Want:  []string{"true"},
		},
		{
			Query: "10 < 1",
			Want:  []string{"false"},
		},
		{
			Query: "10 != 10",
			Want:  []string{"false"},
		},
		{
			Query: "'foo' = 'foo'",
			Want:  []string{"true"},
		},
		{
			Query: "'foo' != 'bar'",
			Want:  []string{"true"},
		},
		{
			Query: "'foo' < 'bar'",
			Want:  []string{"false"},
		},
		{
			Query: "'foo' > 'bar'",
			Want:  []string{"true"},
		},
		{
			Query: "true() = false()",
			Want:  []string{"false"},
		},
		{
			Query: "true() != false()",
			Want:  []string{"true"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalStringFunctionCall(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "concat('foo', '-', 'bar')",
			Want:  []string{"foo-bar"},
		},
		{
			Query: "fn:lower-case('FOOBAR')",
			Want:  []string{"foobar"},
		},
		{
			Query: "fn:upper-case('foobar')",
			Want:  []string{"FOOBAR"},
		},
		{
			Query: "fn:starts-with('foobar', 'foo')",
			Want:  []string{"true"},
		},
		{
			Query: "fn:starts-with('foobar', 'bar')",
			Want:  []string{"false"},
		},
		{
			Query: "fn:ends-with('foobar', 'foo')",
			Want:  []string{"false"},
		},
		{
			Query: "fn:ends-with('foobar', 'bar')",
			Want:  []string{"true"},
		},
		{
			Query: "fn:substring-before('foobar', 'bar')",
			Want:  []string{"foo"},
		},
		{
			Query: "fn:substring-after('foobar', 'foo')",
			Want:  []string{"bar"},
		},
		{
			Query: "fn:compare('foo', 'foo')",
			Want:  []string{"0"},
		},
		{
			Query: "fn:contains('foobar', 'foo')",
			Want:  []string{"true"},
		},
		{
			Query: "fn:contains('foobar', 'test')",
			Want:  []string{"false"},
		},
		{
			Query: "fn:normalize-space('foobar')",
			Want:  []string{"foobar"},
		},
		{
			Query: "fn:normalize-space('   foobar    ')",
			Want:  []string{"foobar"},
		},
		{
			Query: "fn:normalize-space('   foo bar    ')",
			Want:  []string{"foo bar"},
		},
		{
			Query: "fn:normalize-space('   foo   bar    ')",
			Want:  []string{"foo bar"},
		},
		{
			Query: "fn:substring('foobar', 4)",
			Want:  []string{"bar"},
		},
		{
			Query: "fn:substring('foobar', 1, 3)",
			Want:  []string{"foo"},
		},
		{
			Query: "fn:string-length('')",
			Want:  []string{"0"},
		},
		{
			Query: "fn:string-length('foo')",
			Want:  []string{"3"},
		},
		{
			Query: "fn:matches('foobar', 'foo')",
			Want:  []string{"true"},
		},
		{
			Query: "fn:matches('foobar', 'quz')",
			Want:  []string{"false"},
		},
		{
			Query: "fn:replace('foobar', 'o', '0')",
			Want:  []string{"f00bar"},
		},
		{
			Query: "fn:replace('foobar', 'bar', '')",
			Want:  []string{"foo"},
		},
		{
			Query: "fn:tokenize('foo-bar-quz', '-')",
			Want:  []string{"foo", "bar", "quz"},
		},
		{
			Query: "fn:tokenize('foo bar quz')",
			Want:  []string{"foo", "bar", "quz"},
		},
		{
			Query: "fn:tokenize(' foo bar quz ')",
			Want:  []string{"foo", "bar", "quz"},
		},
		{
			Query: "fn:string-join((), '-')",
			Want:  []string{""},
		},
		{
			Query: "fn:string-join(('foo', 'bar', 'quz'), '-')",
			Want:  []string{"foo-bar-quz"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalBoolFunctionCall(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "fn:true()",
			Want:  []string{"true"},
		},
		{
			Query: "fn:not(fn:true())",
			Want:  []string{"false"},
		},
		{
			Query: "fn:false()",
			Want:  []string{"false"},
		},
		{
			Query: "fn:not(fn:false())",
			Want:  []string{"true"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalNumberFunctionCall(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "abs(1)",
			Want:  []string{"1"},
		},
		{
			Query: "abs(-1)",
			Want:  []string{"1"},
		},
		{
			Query: "floor(10.5)",
			Want:  []string{"10"},
		},
		{
			Query: "floor(-10.5)",
			Want:  []string{"-11"},
		},
		{
			Query: "ceiling(10.5)",
			Want:  []string{"11"},
		},
		{
			Query: "ceiling(-10.5)",
			Want:  []string{"-10"},
		},
		{
			Query: "round(2.5)",
			Want:  []string{"3"},
		},
		{
			Query: "round(2.4999)",
			Want:  []string{"2"},
		},
		{
			Query: "sum((1, 2, 3))",
			Want:  []string{"6"},
		},
		{
			Query: "avg((1, 2, 3))",
			Want:  []string{"2"},
		},
		{
			Query: "min((1, 2, 3))",
			Want:  []string{"1"},
		},
		{
			Query: "max((1, 2, 3))",
			Want:  []string{"3"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalSequenceFunctionCall(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "count((1, 2, 3))",
			Want:  []string{"3"},
		},
		{
			Query: "exists(())",
			Want:  []string{"false"},
		},
		{
			Query: "exists((1, 2, 3))",
			Want:  []string{"true"},
		},
		{
			Query: "empty(())",
			Want:  []string{"true"},
		},
		{
			Query: "empty((1, 2, 3))",
			Want:  []string{"false"},
		},
		{
			Query: "tail((1, 2, 3))",
			Want:  []string{"2", "3"},
		},
		{
			Query: "tail((1))",
			Want:  []string{},
		},
		{
			Query: "tail(())",
			Want:  []string{},
		},
		{
			Query: "head((1, 2, 3))",
			Want:  []string{"1"},
		},
		{
			Query: "head(())",
			Want:  []string{},
		},
		{
			Query: "reverse(())",
			Want:  []string{},
		},
		{
			Query: "reverse(('foo', 'bar', 'quz'))",
			Want:  []string{"quz", "bar", "foo"},
		},
		{
			Query: "zero-or-one(())",
			Want:  []string{},
		},
		{
			Query: "zero-or-one((1))",
			Want:  []string{"1"},
		},
		{
			Query: "exactly-one((1))",
			Want:  []string{"1"},
		},
		{
			Query: "one-or-more((1))",
			Want:  []string{"1"},
		},
		{
			Query: "one-or-more(('foo', 'bar'))",
			Want:  []string{"foo", "bar"},
		},
	}
	testEvalValue(t, tests)
}

func testEvalNodeFunctionCall(t *testing.T) {
	tests := []evalTestCase{
		{
			Query: "name(/library)",
			Want:  []string{"library"},
		},
		{
			Query: "local-name(/library)",
			Want:  []string{"library"},
		},
		{
			Query: "namespace-uri(/library)",
			Want:  []string{""},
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
	ctx := createTestContext()
	for _, tt := range tests {
		res, err := ExecFrom(tt.Query, doc, ctx)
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
	ctx := createTestContext()
	for _, tt := range tests {
		res, err := ExecFrom(tt.Query, doc, ctx)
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

func createTestContext() *Context {
	ctx := DefaultContext()
	ctx.RegisterVar("myYear", 2015.0)
	ctx.RegisterVar("myVersion", "v")
	return ctx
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
