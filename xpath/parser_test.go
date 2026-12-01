package xpath

import (
	"strings"
	"testing"
)

func TestParserValidExpr(t *testing.T) {
	tests := []string{
		"/",
		"/foo",
		"/foo[1]",
		"/foo[position() = 1]",
		"/foo[@id and @active]",
		"/foo[@id or @name]",
		"/foo/bar",
		"/foo/self::bar",
		"//foo/bar",
		"/ns:foo",
		"count(/foo)",
		"/foo | /bar",
		"/foo union /bar union /quz",
		"/foo except /quz",
		"/foo[@bar = $var]",
		"/foo/(./bar | ./quz)/it[@attr = '10']",
	}
	for _, q := range tests {
		_, err := parseExpr(q)
		if err != nil {
			t.Errorf("%s(%s): unexpected error parsing expression: %s", t.Name(), q, err)
		}
	}
}

type AstTestCase struct {
	Query string
	Want  Expr
}

func TestParserAst(t *testing.T) {
	t.Run("associativity", testParserAssociativity)
	t.Run("set", testParserSet)
	t.Run("paths", testParsePaths)
	t.Run("call", testParseCalls)
	t.Run("loop", testParseLoop)
	t.Run("if", testParseIf)
	t.Run("let", testParseLet)
}

func testParseIf(t *testing.T) {
	tests := []AstTestCase{
		{
			Query: "if (1 = 1) then /foo else /bar",
			Want: conditional{
				Test: createBinary(
					createNumber(1),
					createNumber(1),
					Eq,
				),
				Csq: createPath(
					createRoot(),
					axisStep(ChildAxis, createName("", "foo")),
				),
				Alt: createPath(
					createRoot(),
					axisStep(ChildAxis, createName("", "bar")),
				),
			},
		},
	}
	testAstParser(t, tests)
}

func testParseLet(t *testing.T) {
	tests := []AstTestCase{
		{
			Query: "let $a := 1 return /foo",
			Want: let{
				Values: []assign{
					createAssignment("a", createNumber(1)),
				},
				Body: createPath(
					createRoot(),
					axisStep(ChildAxis, createName("", "foo")),
				),
			},
		},
		{
			Query: "let $a := 1, $b := /bar return /foo",
			Want: let{
				Values: []assign{
					createAssignment("a", createNumber(1)),
					createAssignment("b",
						createPath(
							createRoot(),
							axisStep(ChildAxis, createName("", "bar")),
						),
					),
				},
				Body: createPath(
					createRoot(),
					axisStep(ChildAxis, createName("", "foo")),
				),
			},
		},
		{
			Query: "let $a := / return /foo",
			Want: let{
				Values: []assign{
					createAssignment("a", createRoot()),
				},
				Body: createPath(
					createRoot(),
					axisStep(ChildAxis, createName("", "foo")),
				),
			},
		},
	}
	testAstParser(t, tests)
}

func testParseLoop(t *testing.T) {
	tests := []AstTestCase{
		{
			Query: "for $a in (1, 2) return /foo",
			Want: loop{
				Values: []assign{
					createAssignment("a",
						createList(
							createNumber(1),
							createNumber(2),
						),
					),
				},
				Body: path{
					createRoot(),
					axisStep(ChildAxis, createName("", "foo")),
				},
			},
		},
		{
			Query: "for $a in (1, 2), $b in / return /foo",
			Want: loop{
				Values: []assign{
					createAssignment("a",
						createList(
							createNumber(1),
							createNumber(2),
						),
					),
					createAssignment("b", createRoot()),
				},
				Body: createPath(
					createRoot(),
					axisStep(ChildAxis, createName("", "foo")),
				),
			},
		},
	}
	testAstParser(t, tests)
}

func testParseCalls(t *testing.T) {
	tests := []AstTestCase{}
	testAstParser(t, tests)
}

func testParsePaths(t *testing.T) {
	tests := []AstTestCase{
		{
			Query: "/",
			Want:  createRoot(),
		},
		{
			Query: "/foo",
			Want: createPath(
				createRoot(),
				axisStep(
					ChildAxis,
					createName("", "foo"),
				),
			),
		},
		{
			Query: "foo",
			Want: axisStep(
				ChildAxis,
				createName("", "foo"),
			),
		},
		{
			Query: "@foo",
			Want:  attributeStep(createName("", "foo")),
		},
		{
			Query: "@*",
			Want:  attributeStep(createName("", "*")),
		},
		{
			Query: "@*:foo",
			Want:  attributeStep(createName("*", "foo")),
		},
		{
			Query: "@foo:*",
			Want:  attributeStep(createName("foo", "*")),
		},
		{
			Query: ".",
			Want:  current{},
		},
		{
			Query: "..",
			Want:  parentStep(),
		},
		{
			Query: "/foo[@id]",
			Want: createPath(
				createRoot(),
				createPredicate(
					axisStep(
						ChildAxis,
						createName("", "foo"),
					),
					attributeStep(
						createName("", "id"),
					),
				),
			),
		},
		{
			Query: "/foo[@id = $bar]",
			Want: createPath(
				createRoot(),
				createPredicate(
					axisStep(
						ChildAxis,
						createName("", "foo"),
					),
					createBinary(
						attributeStep(
							createName("", "id"),
						),
						createVariable("bar"),
						Eq,
					),
				),
			),
		},
		{
			Query: "/*:foo",
			Want: createPath(
				createRoot(),
				axisStep(
					ChildAxis,
					createName("*", "foo"),
				),
			),
		},
		{
			Query: "/foo:*",
			Want: createPath(
				createRoot(),
				axisStep(
					ChildAxis,
					createName("foo", "*"),
				),
			),
		},
		{
			Query: "/*:*",
			Want: createPath(
				createRoot(),
				axisStep(
					ChildAxis,
					createName("*", "*"),
				),
			),
		},
		{
			Query: "//foo:bar",
			Want: createPath(
				createPath(
					createRoot(),
					descendantOrSelfStep(),
				),
				axisStep(
					ChildAxis,
					createName("foo", "bar"),
				),
			),
		},
		{
			Query: "/self::bar",
			Want: createPath(
				createRoot(),
				axisStep(
					SelfAxis,
					createName("", "bar"),
				),
			),
		},
	}
	testAstParser(t, tests)
}

func testParserSet(t *testing.T) {
	tests := []AstTestCase{
		{
			Query: "foo | bar union quz",
			Want: createUnion(
				createUnion(
					axisStep(ChildAxis, createName("", "foo")),
					axisStep(ChildAxis, createName("", "bar")),
				),
				axisStep(ChildAxis, createName("", "quz")),
			),
		},
		{
			Query: "foo intersect bar",
			Want: createIntersect(
				axisStep(ChildAxis, createName("", "foo")),
				axisStep(ChildAxis, createName("", "bar")),
			),
		},
		{
			Query: "foo union bar except quz",
			Want: createUnion(
				axisStep(ChildAxis, createName("", "foo")),
				createExcept(
					axisStep(ChildAxis, createName("", "bar")),
					axisStep(ChildAxis, createName("", "quz")),
				),
			),
		},
		{
			Query: "foo intersect bar union quz",
			Want: createUnion(
				createIntersect(
					axisStep(ChildAxis, createName("", "foo")),
					axisStep(ChildAxis, createName("", "bar")),
				),
				axisStep(ChildAxis, createName("", "quz")),
			),
		},
		{
			Query: "foo except bar intersect quz",
			Want: createIntersect(
				createExcept(
					axisStep(ChildAxis, createName("", "foo")),
					axisStep(ChildAxis, createName("", "bar")),
				),
				axisStep(ChildAxis, createName("", "quz")),
			),
		},
	}
	testAstParser(t, tests)
}

func testParserAssociativity(t *testing.T) {
	tests := []AstTestCase{
		{
			Query: "1+2*3",
			Want: createBinary(
				createNumber(1),
				createBinary(
					createNumber(2),
					createNumber(3),
					Mul,
				),
				Add,
			),
		},
		{
			Query: "1+(2*3)",
			Want: createBinary(
				createNumber(1),
				createBinary(
					createNumber(2),
					createNumber(3),
					Mul,
				),
				Add,
			),
		},
		{
			Query: "(1+2)*3",
			Want: createBinary(
				createBinary(
					createNumber(1),
					createNumber(2),
					Add,
				),
				createNumber(3),
				Mul,
			),
		},
		{
			Query: "-1 + 2",
			Want: createBinary(
				createUnary(
					createNumber(1),
					Sub,
				),
				createNumber(2),
				Add,
			),
		},
		{
			Query: "-(1 + 2)",
			Want: createUnary(
				createBinary(
					createNumber(1),
					createNumber(2),
					Add,
				),
				Sub,
			),
		},
		{
			Query: "10 div 5 * 2",
			Want: createBinary(
				createBinary(
					createNumber(10),
					createNumber(5),
					Div,
				),
				createNumber(2),
				Mul,
			),
		},
	}
	testAstParser(t, tests)
}

func testAstParser(t *testing.T, tests []AstTestCase) {
	t.Helper()
	for _, tt := range tests {
		got, err := parseExpr(tt.Query)
		if err != nil {
			t.Errorf("%s(%s): fail to parse expression: %s", t.Name(), tt.Query, err)
			continue
		}
		if tt.Want.String() != got.String() {
			t.Errorf("%s(%s): expressions mismatched! want %s, got %s", t.Name(), tt.Query, tt.Want, got)
		}
	}
}

func parseExpr(str string) (Expr, error) {
	p := NewParser(strings.NewReader(str))
	return p.Parse()
}
