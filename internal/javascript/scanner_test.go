package javascript

import (
	"fmt"
	"strings"
	"testing"
)

// show writes calls one per line: "<line> <kind> <titles> <links>".
func show(calls []*call) string {
	var out []string
	for _, c := range calls {
		titles := c.titles
		if !c.fixed {
			titles = "?"
		}
		line := fmt.Sprintf("%d %s %q", c.line, map[callKind]string{kindTest: "test", kindGroup: "group", kindSubtest: "sub"}[c.kind], titles)
		for _, l := range c.links {
			line += " " + l.Raw
			if l.Key == "" {
				line += "!"
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func checkScan(t *testing.T, name, ext, src, want string) {
	t.Helper()
	calls, err := scan("a.test"+ext, src, ext)
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if got := show(calls); got != want {
		t.Errorf("%s:\n got %s\nwant %s", name, got, want)
	}
}

// Spec: 004/FR-002
func TestScanNames(t *testing.T) {
	for name := range testNames {
		checkScan(t, name, ".js", name+"('a', f)", `1 test "a"`)
	}
	for name := range groupNames {
		checkScan(t, name, ".js", name+"('a', f)", `1 group "a"`)
	}
	for name, args := range modifiers {
		src := "test." + name + "('a', f)"
		if args {
			src = "test." + name + "([1, 2])('a', f)"
		}
		checkScan(t, name, ".js", src, `1 test "a"`)
	}
	for name, src := range map[string]string{
		"several modifiers":     "test.concurrent.only.each([1])('a', f)",
		"table in a template":   "test.each`a\n${1}`('a', f)",
		"plain template table":  "test.each`a`('a', f)",
		"type arguments":        "test.each<{ a: Array<string> }>([1])('a', f)",
		"type arguments, plain": "test<Ctx>('a', f)",
		"on several lines":      "test\n  .skip\n  ('a', f)",
		"await":                 "await test('a', f)",
		"no semicolon":          "test('a', f)\n{ b }",
	} {
		checkScan(t, name, ".ts", src, `1 test "a"`)
	}
	for name, src := range map[string]string{
		"member of another object": "x.test('a', f)",
		"optional member":          "x?.it('a', f)",
		"hook":                     "test.before(() => {}); test.after(f); beforeEach(f)",
		"unknown member":           "test.extend({})('a', f); test.describe('a', f)",
		"method":                   "class A { test(a) { } }; x = { it() { } }",
		"function":                 "function test(a) { }\nfunction describe(a)\n{ }",
		"constructor":              "new test('a', f)",
		"name only":                "x = test; y = { test: 1, it: [test] }",
		"table without a call":     "x = test.each; test.each([1])",
		"text":                     "x = \"test('a', f)\"; y = `it('a', f)`; z = /test('a')/",
		"comment":                  "// test('a', f)\n/* it('a', f) */",
	} {
		checkScan(t, name, ".js", src, "")
	}
}

// Spec: 004/FR-002
// Spec: 004/FR-008
func TestScanGroupsAndTitles(t *testing.T) {
	checkScan(t, "nesting", ".js", `
describe('a', () => {
  it('b', () => {});
  suite("c", () => { test('d', f) });
});
for (const x of y) if (x) test('loop', f);
function helper() { it('helper', f) }
test('e', async (t) => {
  await t.test('sub', () => {});
  test('own sub', f);
  /re/.test('a', b); re.test('a'); expect(x.test(y, z));
  describe('group in a test', () => { it('deep', f) });
});
test('last', f);
`, `2 group "a"
3 test "a > b"
4 group "a > c"
4 test "a > c > d"
6 test "loop"
7 test "helper"
8 test "e"
9 sub "e > sub"
10 sub "e > own sub"
12 sub "e > group in a test"
12 sub "e > group in a test > deep"
14 test "last"`)

	for src, want := range map[string]string{
		`'it\'s "a"'`:              `it's "a"`,
		`"\x41\u0042\u{43}\t\\\q"`: "ABC\t\\q",
		`'\ud83d\ude00 \u{1f600}'`: "😀 😀",
		"'a\\\nb'":                 "ab",
		"'a\\\r\nb'":               "ab",
		"`a\r\nb`":                 "a\nb",
		"`a ${'`'}`":               "?",
		"'a' + `b` + \"c\"":        "abc",
		`'a' + b`:                  "?",
		`'a'.trim()`:               "?",
		`name`:                     "?",
		`f`:                        "?",
		`{ skip: true }`:           "?",
		`'100% $1 a > b (c/d), e'`: "100% $1 a > b (c/d), e",
		`'ação'`:                   "ação",
		`''`:                       "",
	} {
		kind := `1 test %q`
		checkScan(t, src, ".js", "test("+src+", f)", fmt.Sprintf(kind, want))
	}
	checkScan(t, "no arguments", ".js", "test()", `1 test "?"`)
	checkScan(t, "title only", ".js", "test.todo('a')", `1 test "a"`)
	checkScan(t, "run-time group", ".js", "describe(x, () => { it('a', f) })", "1 group \"?\"\n1 test \"?\"")
	for title, fixed := range map[string]bool{"adds": true, "50% off": true, "costs $5": true, "adds %i": false, "is %%": false, "of $name": false, "of $#": false} {
		want := title
		if !fixed {
			want = "?"
		}
		checkScan(t, title, ".js", "test.each([1])('"+title+"', f)", fmt.Sprintf("1 test %q", want))
		checkScan(t, title, ".js", "test('"+title+"', f)", fmt.Sprintf("1 test %q", title))
	}
}

// Spec: 004/FR-003
// Spec: 004/FR-004
func TestScanLinks(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"comment", "// Spec: 001/FR-001\ntest('a', f)", `2 test "a" 001/FR-001`},
		{"comment, CRLF", "// Spec: 001/FR-001\r\ntest('a', f)\r\n", `2 test "a" 001/FR-001`},
		{"several, with other lines", "// Note\n// Spec: 001/FR-002\n// more\n// Spec: 001/FR-001\n// end\ntest('a', f)", `6 test "a" 001/FR-001 001/FR-002`},
		{"in a group", "describe('g', () => {\n  // Spec: 001/FR-001\n  it('a', f)\n})", "1 group \"g\"\n3 test \"g > a\" 001/FR-001"},
		{"title", "test('[001/FR-001] a [001/FR-002]', f)", `1 test "[001/FR-001] a [001/FR-002]" 001/FR-001 001/FR-002`},
		{"both", "// Spec: 001/FR-001\ntest('[001/FR-001] a', f)", `2 test "[001/FR-001] a" 001/FR-001`},
		{"malformed", "// Spec: FR-001\ntest('a [slow]', f)", `2 test "a [slow]" FR-001!`},
		{"await", "// Spec: 001/FR-001\nawait test('a', f)", `2 test "a" 001/FR-001`},
		{"assignment over two lines", "// Spec: 001/FR-001\nconst p =\n  test('a', f)", `3 test "a" 001/FR-001`},
		{"loop", "// Spec: 001/FR-001\nfor (const x of y)\n  test('a', f)", `3 test "a" 001/FR-001`},
		{"table", "// Spec: 001/FR-001\ntest.each([\n  1,\n])('a', f)", `2 test "a" 001/FR-001`},
		{"inside a test's body", "test('a', () => {\n  // Spec: 001/FR-001\n  check()\n})\ntest('b', f)", "1 test \"a\"\n5 test \"b\""},

		{"blank line", "// Spec: 001/FR-001\n\ntest('a', f)", `3 test "a"`},
		{"blank line inside the block", "// Spec: 001/FR-001\n\n// Spec: 001/FR-002\ntest('a', f)", `4 test "a" 001/FR-002`},
		{"block comment", "/* Spec: 001/FR-001 */\ntest('a', f)", `2 test "a"`},
		{"after code on the line above", "x() // Spec: 001/FR-001\ntest('a', f)", `2 test "a"`},
		{"after the call", "test('a', f) // Spec: 001/FR-001\ntest('b', f)", "1 test \"a\"\n2 test \"b\""},
		{"commented-out test", "// Spec: 001/FR-001\n// test('old', f)\ntest('a', f)", `3 test "a"`},
		{"commented-out variant", "// Spec: 001/FR-001\n//   await it.only('old', () => {\n// })\n// Spec: 001/FR-002\ntest('a', f)", `5 test "a" 001/FR-002`},
		{"prose that starts with a test name", "// Spec: 001/FR-001\n// test. All of it\n// it works\ntest('a', f)", `4 test "a" 001/FR-001`},
		{"prose with a bracket", "// Spec: 001/FR-001\n// it (the parser) works\ntest('a', f)", `3 test "a" 001/FR-001`},
		{"another statement first", "// Spec: 001/FR-001\nconst x = 1\ntest('a', f)", `3 test "a"`},
		{"a function first", "// Spec: 001/FR-001\nfunction x() {}\ntest('a', f)", `3 test "a"`},
		{"an object first", "// Spec: 001/FR-001\nx = { a: 1 }\ntest('a', f)", `3 test "a"`},
		{"a call first", "// Spec: 001/FR-001\nx(() => {}); test('a', f)", `2 test "a"`},
		{"text in a string", "x = `\n// Spec: 001/FR-001\n`\ntest('a', f)", `4 test "a"`},
	} {
		checkScan(t, c.name, ".js", c.src, c.want)
	}

	calls, err := scan("x/a.test.js", "// Spec: 001/FR-001\ntest('a', f)\ntest(\n  '[001/FR-002] b', f)", ".js")
	if err != nil {
		t.Fatal(err)
	}
	if a, b := calls[0].links[0].Where.String(), calls[1].links[0].Where.String(); a != "x/a.test.js:1" || b != "x/a.test.js:4" {
		t.Errorf("links at %s and %s", a, b)
	}
}

// Spec: 004/FR-020
func TestScanMismatch(t *testing.T) {
	_, err := scan("a.test.js", "\n// Spec: 001/FR-003\ntest('[001/FR-004] a', f)", ".js")
	want := "3: the comment links to 001/FR-003 but the title links to 001/FR-004; make both equal or keep only one"
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
	// Two calls with the same titles are not compared with each other.
	checkScan(t, "two calls", ".js", "// Spec: 001/FR-001\ntest('a', f)\n// Spec: 001/FR-002\ntest('a', f)", "2 test \"a\" 001/FR-001\n4 test \"a\" 001/FR-002")
}

// Spec: 004/FR-015
func TestScanTitlesTooLong(t *testing.T) {
	src := "describe('" + strings.Repeat("a", 1<<20) + "', () => {" + strings.Repeat("it('b', f);", 100) + "})"
	if _, err := scan("a.test.js", src, ".js"); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("error = %v", err)
	}
}
