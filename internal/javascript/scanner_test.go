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

// Spec: 004/FR-012
func TestScanMarks(t *testing.T) {
	for _, c := range []struct {
		src  string
		want mark
	}{
		{"test('a', f)", markNone},
		{"test.todo('a')", markTodo},
		{"it.concurrent.todo('a')", markTodo},
		{"test.fails('a', f)", markFails},
		{"test.failing('a', f)", markFails},
		{"test.failing.each([1])('a', f)", markFails},
		{"it.expectFailure('a', f)", markFails},
		{"test.skip('a', f)", markNone},
		{"test('a', { todo: true }, f)", markTodo},
		{"test('a', { todo: 'later' }, f)", markTodo},
		{"test('a', { timeout: 5, 'todo': isCI() }, f)", markTodo},
		{"test('a', { todo }, f)", markTodo},
		{"test('a', { fails: x || false }, f)", markFails},
		{"test('a', { expectFailure: /re/ }, f)", markFails},
		{"test('a', f, { fails: true })", markFails},
		{"test('a', { todo: false }, f)", markNone},
		{"test('a', { todo: false, fails: true }, f)", markFails},
		{"test('a', { fails: false, }, f)", markNone},
		{"test('a', { plan: { todo: 1 }, x: todo }, f)", markNone},
		{"test('a', { x: y.todo, tags: ['b', todo] }, f)", markNone},
		{"test('a', () => { x({ a, todo: true }); g(1, { todo: true }) })", markNone},
		{"test('a', options, f)", markNone},
		{"describe.todo('g', () => { test('a', f) })", markTodo},
		{"describe('g', { todo: true }, () => { describe('h', () => { test('a', f) }) })", markTodo},
		{"describe('g', { fails: true }, () => { test.todo('a') })", markTodo},
		{"describe('g', { todo: true }, f); test('a', f)", markNone},
	} {
		calls, err := scan("a.test.js", c.src, ".js")
		if err != nil || len(calls) == 0 {
			t.Errorf("%s: %v, %d calls", c.src, err, len(calls))
			continue
		}
		if got := calls[len(calls)-1].mark; got != c.want {
			t.Errorf("%s: mark %d, want %d", c.src, got, c.want)
		}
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

func checkScanError(t *testing.T, name, src, want string) {
	t.Helper()
	calls, err := scan("a.test.ts", src, ".ts")
	if err == nil {
		t.Errorf("%s: no error, calls:\n%s", name, show(calls))
	} else if err.Error() != want {
		t.Errorf("%s:\n got %s\nwant %s", name, err, want)
	}
}

// Spec: 004/FR-006
func TestScanLinkedTestsNeedFixedTitles(t *testing.T) {
	const own = ": a linked test needs a fixed title; this title is built at run time"
	for _, c := range []struct{ name, src, want string }{
		{"comment", "// Spec: 001/FR-001\ntest(`a ${x}`, f)", "2" + own},
		{"title", "\ntest(`[001/FR-001] a ${x}`, f)", "2" + own},
		{"title, after the variable part", "test(`${x} [001/FR-001]`, f)", "1" + own},
		{"title joined with a name", "test('[001/FR-001] ' + x, f)", "1" + own},
		{"title changed by a call", "test('[001/FR-001] a'.trim(), f)", "1" + own},
		{"constant", "// Spec: 001/FR-001\ntest(NAME, f)", "2" + own},
		{"malformed link", "test(`[FR-001] ${x}`, f)", "1" + own},
		{"table", "// Spec: 001/FR-001\ntest.each([1])('adds %i', f)", "2" + own},
		{"table with for", "// Spec: 001/FR-001\ntest.for([1])('adds $a', f)", "2" + own},
		{"group", "\ndescribe(x, () => {\n  describe('b', () => {\n    test('[001/FR-001] a', f)\n  })\n})",
			"2: a linked test needs a fixed title; the title of this group, around the linked test on line 4, is built at run time"},
		{"group over a table", "describe.each([1])('%s', () => {\n  // Spec: 001/FR-001\n  test('a', f)\n})",
			"1: a linked test needs a fixed title; the title of this group, around the linked test on line 3, is built at run time"},
	} {
		checkScanError(t, c.name, c.src, c.want)
	}
	checkScan(t, "a table with a fixed title", ".js", "test.each([1])('[001/FR-001] a', f)", `1 test "[001/FR-001] a" 001/FR-001`)
	checkScan(t, "link text outside the title", ".js", "test(`a ${b('[001/FR-001]')}`, () => '[001/FR-001]')", `1 test "?"`)
}

// Spec: 004/FR-007
func TestScanMisplacedLinks(t *testing.T) {
	const (
		places  = ", which is not a test; links go right above a test or in its title"
		subtest = "a subtest; link the test that contains it, or use a group of tests"
		link    = "// Spec: 001/FR-001\n"
	)
	for _, c := range []struct{ name, src, want string }{
		{"group", "\n" + link + "describe('a', f)", `2: "// Spec:" is on describe` + places},
		{"group with a modifier", link + "describe.only('a', f)", `1: "// Spec:" is on describe.only` + places},
		{"group title", "suite('[001/FR-001] a', f)", `1: "[001/FR-001]" is in the title of suite` + places},
		{"run-time group title", "describe(`[001/FR-001] ${x}`, f)", `1: "[001/FR-001]" is in the title of describe` + places},
		{"hook", link + "beforeEach(() => {})", `1: "// Spec:" is on beforeEach` + places},
		{"hook of test", link + "test.before(() => {})", `1: "// Spec:" is on test.before` + places},
		{"hook in a group", "describe('g', () => {\n" + link + "  beforeEach(f)\n})", `2: "// Spec:" is on beforeEach` + places},
		{"helper", link + "function check() { test('a', f) }", `1: "// Spec:" is on function` + places},
		{"import", link + "import x from 'x'", `1: "// Spec:" is on import` + places},
		{"after a test", "test('a', f)\n" + link + "const x = 1", `2: "// Spec:" is on const` + places},
		{"other statement", link + "[1].forEach(f)", `1: "// Spec:" is on a statement` + places},
		{"object before a test", link + "x = { a: 1 }\ntest('a', f)", `1: "// Spec:" is on x` + places},
		{"call before a test", link + "x.y(() => {}); test('a', f)", `1: "// Spec:" is on x.y` + places},
		{"subtest comment", "test('a', async (t) => {\n" + link + "await t.test('b', f)\n})", `2: "// Spec:" is on ` + subtest},
		{"subtest title", "test('a', (t) => {\n  t.test('[001/FR-001] b', f)\n})", `2: "[001/FR-001]" is in the title of ` + subtest},
		{"test inside a test", "test('a', () => {\n" + link + "it('b', f)\n})", `2: "// Spec:" is on ` + subtest},
		{"first by line", "describe('[001/FR-002] b', () => {\n" + link + "x()\n})\n// Spec: 001/FR-001\ntest(x, f)", `1: "[001/FR-002]" is in the title of describe` + places},
		{"mismatch before a misplaced link", link + "test('[001/FR-002] a', f)\n" + link + "x()",
			"2: the comment links to 001/FR-001 but the title links to 001/FR-002; make both equal or keep only one"},
	} {
		checkScanError(t, c.name, c.src, c.want)
	}

	for name, src := range map[string]string{
		"close value on a group":        "// Spec: FR-001\ndescribe('[FR-001] a', f)",
		"close value on a statement":    "// Spec: 001\nx()",
		"close value on a subtest":      "test('a', (t) => {\n// Spec: FR-001\nt.test('[FR-1] b', f)\n})",
		"statement in a test's body":    "test('a', () => {\n" + link + "check()\n})",
		"end of a group":                "describe('a', () => {\n" + link + "})",
		"end of the file":               link,
		"blank line below":              link + "\ndescribe('a', f)",
		"commented-out test on a group": link + "// test('a', f)\ndescribe('a', f)",
		"text in a test's body":         "test('a', () => { x('[001/FR-001]') })",
	} {
		calls, err := scan("a.test.ts", src, ".ts")
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, c := range calls {
			if len(c.links) != 0 {
				t.Errorf("%s: links %v", name, c.links)
			}
		}
	}
}
