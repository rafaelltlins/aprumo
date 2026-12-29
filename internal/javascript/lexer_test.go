package javascript

import (
	"strings"
	"testing"
)

// dump writes tokens in a compact form, one space between them.
func dump(toks []token) string {
	out := make([]string, len(toks))
	for i, t := range toks {
		switch t.kind {
		case tokString:
			out[i] = "'" + t.text + "'"
		case tokTemplate:
			out[i] = "`" + t.text + "`"
		case tokTemplateHead:
			out[i] = "`{"
		case tokTemplateText:
			out[i] = "~" + t.text
		case tokTemplateTail:
			out[i] = "}`"
		case tokRegex:
			out[i] = "re:" + t.text
		case tokJSX:
			out[i] = "<jsx>"
		default:
			out[i] = t.text
		}
	}
	return strings.Join(out, " ")
}

// Spec: 004/FR-015
func TestLexerHardCases(t *testing.T) {
	for _, c := range []struct{ name, ext, src, want string }{
		{"strings", ".js", `a('it\'s', "x // y")`, `a ( 'it\'s' , 'x // y' )`},
		{"string over two lines", ".js", "f('a\\\nb', 1)", "f ( 'a\\\nb' , 1 )"},
		{"string over two CRLF lines", ".js", "f('a\\\r\nb', 1)", "f ( 'a\\\r\nb' , 1 )"},
		{"plain template", ".js", "f(`a 'b' $c {d}`)", "f ( `a 'b' $c {d}` )"},
		{"nested templates", ".js", "`a${b(`c${d}`)}e` / 2", "`{ ~a ${ b ( `{ ~c ${ d $} }` ) $} ~e }` / 2"},
		{"object in a substitution", ".js", "`${{a: 1}.a / 2}`", "`{ ${ { a : 1 } . a / 2 $} }`"},
		{"escaped substitution", ".js", "`a\\${b}\\``", "`a\\${b}\\``"},

		{"division", ".js", "a / b / c", "a / b / c"},
		{"division after a call", ".js", "f(x) / 2 / g[1] / 3", "f ( x ) / 2 / g [ 1 ] / 3"},
		{"regular expression after a condition", ".js", "if (x) /re/.test(y)", "if ( x ) re:/re/ . test ( y )"},
		{"regular expression after a keyword", ".js", "return /a'b/g", "return re:/a'b/g"},
		{"property named like a keyword", ".js", "a.return / b / c", "a . return / b / c"},
		{"character class", ".js", `x = /[/'"\]]\//.exec(s)`, `x = re:/[/'"\]]\// . exec ( s )`},
		{"division after an object", ".js", "x = {a: 1} / 2 / 3", "x = { a : 1 } / 2 / 3"},
		{"regular expression after a block", ".js", "if (a) { b }\n/re/.test(c)", "if ( a ) { b } re:/re/ . test ( c )"},
		{"division after increment", ".js", "a++ / b / c", "a ++ / b / c"},
		{"division after non-null", ".ts", "a! / b / c", "a ! / b / c"},
		{"not a regular expression", ".js", "a = b && !/re/.test(c)", "a = b & & ! re:/re/ . test ( c )"},
		{"for await", ".js", "for await (const a of b) /re/.test(a)", "for await ( const a of b ) re:/re/ . test ( a )"},

		{"JSX text with quotes", ".jsx", "f(<p>it's // fine {a} `</p>)", "f ( ${ a $} <jsx> )"},
		{"JSX attributes", ".jsx", `x = <A b="'>" c={d => '>'} {...e} />`, "x = ${ d => '>' $} ${ ... e $} <jsx>"},
		{"JSX attribute holding an element", ".jsx", "x = <A b=<i>'</i> />", "x = <jsx> <jsx>"},
		{"nested JSX and fragments", ".js", "return <><a>x</a><b/></>", "return <jsx> <jsx> <jsx>"},
		{"comparison is not JSX", ".js", "a < b, c > d", "a < b , c > d"},
		{"JSX with type arguments", ".tsx", "x = <Foo<string> a='}'>'</Foo>", "x = <jsx>"},
		{"generic arrow with a comma", ".tsx", "f = <T,>(x: T) => x", "f = < T , > ( x : T ) => x"},
		{"generic arrow with extends", ".tsx", "f = <T extends U>(x: T) => x", "f = < T extends U > ( x : T ) => x"},
		{"generic function type", ".tsx", "type F = <T>(x: T) => T", "type F = < T > ( x : T ) => T"},
		{"type assertion", ".ts", "x = <T>y / 2 / 3", "x = < T > y / 2 / 3"},
		{"type assertion", ".mts", "x = <T>'a'", "x = < T > 'a'"},
		{"type assertion", ".cts", "x = <T>'a'", "x = < T > 'a'"},
		{"type arguments", ".tsx", "test.each<Row>([1])('a')", "test . each < Row > ( [ 1 ] ) ( 'a' )"},

		{"comments", ".js", "a // b '\n/* c ' \n */ d", "a d"},
		{"hashbang", ".mjs", "#!/usr/bin/env node 'x\na", "a"},
		{"BOM", ".js", "\ufeffa", "a"},
		{"BOM and hashbang", ".js", "\ufeff#!/bin/node '\na", "a"},
		{"CRLF", ".js", "a\r\n// '\r\nb", "a b"},
		{"numbers", ".js", "1.5e+3 - 0xe+1 + 1_000n + .5", "1.5e+3 - 0xe + 1 + 1_000n + .5"},
		{"optional chaining", ".js", "a?.b ? .5 : a?.5:1", "a ?. b ? .5 : a ? .5 : 1"},
		{"private and accented names", ".js", "this.#ação = $_\\u0061", "this . #ação = $_\\u0061"},
		{"escaped name", ".js", "\\u{61}b(c)", "\\u{61}b ( c )"},
		{"no semicolon before a block", ".js", "test('a', f)\n{ b }", "test ( 'a' , f ) { b }"},
		{"empty file", ".js", "", ""},
	} {
		got, err := lex(c.src, c.ext)
		if err != nil {
			t.Errorf("%s (%s): %v", c.name, c.ext, err)
			continue
		}
		if d := dump(got.toks); d != c.want {
			t.Errorf("%s (%s):\n got %s\nwant %s", c.name, c.ext, d, c.want)
		}
	}
}

// Spec: 004/FR-015
func TestLexerLinesAndComments(t *testing.T) {
	src := "#!x\r\n// one\r\na // two\r\n/* three\r\n*/ b(`x\r\n${c}`)\r\n\t// four \r\nd"
	got, err := lex(src, ".js")
	if err != nil {
		t.Fatal(err)
	}
	lines := map[string]int{}
	for _, tk := range got.toks {
		if tk.kind == tokIdent {
			lines[tk.text] = tk.line
		}
	}
	for name, want := range map[string]int{"a": 3, "b": 5, "c": 6, "d": 8} {
		if lines[name] != want {
			t.Errorf("line of %s = %d, want %d", name, lines[name], want)
		}
	}
	// Block comments and "#!" are not kept: they cannot hold a link.
	want := []comment{{line: 2, text: " one", own: true}, {line: 3, text: " two"}, {line: 7, text: " four ", own: true}}
	if len(got.comments) != len(want) {
		t.Fatalf("comments = %+v, want %+v", got.comments, want)
	}
	for i := range want {
		if got.comments[i] != want[i] {
			t.Errorf("comment %d = %+v, want %+v", i, got.comments[i], want[i])
		}
	}
}

// Spec: 004/FR-015
func TestLexerErrors(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"\n'abc\n'", "2: unterminated string"},
		{"\n\"abc", "2: unterminated string"},
		{"\n`a\n\n", "2: unterminated template"},
		{"\n`a${b\n", "2: unterminated template"},
		{"\n/* a\n\n", "2: unterminated comment"},
		{"\nx = /ab\n", "2: unterminated regular expression"},
		{"\nx = <a>\n\n", "2: unterminated JSX element"},
		{"\nx = <a\n\n", "2: unterminated JSX element"},
		{"\nx = <a b='\n\n", "2: unterminated JSX element"},
		{"\nx = <a>{b\n", "2: unterminated JSX element"},
		{"\nx = <a></a\n", "2: unterminated JSX element"},
		{"\nf(a\n\n", "2: '(' is never closed"},
		{"\n[a\n\n", "2: '[' is never closed"},
		{"\n{ a\n\n", "2: '{' is never closed"},
		{"a\n)", "2: unexpected ')'"},
		{"(a\n]", "2: unexpected ']'"},
		{"(a\n}", "2: unexpected '}'"},
		{"`${(a\n}`", "2: unexpected '}'"},
	} {
		_, err := lex(c.src, ".jsx")
		if err == nil || err.Error() != c.want {
			t.Errorf("lex(%q) error = %v, want %q", c.src, err, c.want)
		}
	}
}

// Spec: 004/FR-015
func TestLexerDepthLimit(t *testing.T) {
	for _, c := range []struct{ name, open, shut string }{
		{"brackets", "(", ")"},
		{"JSX", "<a>", "</a>"},
	} {
		nest := func(n int) string {
			return "x = " + strings.Repeat(c.open, n) + strings.Repeat(c.shut, n)
		}
		if _, err := lex(nest(maxDepth), ".jsx"); err != nil {
			t.Errorf("%s, %d levels: %v", c.name, maxDepth, err)
		}
		_, err := lex(nest(maxDepth+1), ".jsx")
		if err == nil || !strings.Contains(err.Error(), "nested more than 1000 levels") {
			t.Errorf("%s, %d levels: error = %v", c.name, maxDepth+1, err)
		}
	}
	// Far beyond the limit, nothing recurses.
	if _, err := lex(strings.Repeat("`${", 1<<20), ".js"); err == nil {
		t.Error("deeply nested templates: no error")
	}
}

// FuzzLexer checks that any input ends without a panic, with tokens in line order.
func FuzzLexer(f *testing.F) {
	for _, s := range []string{"`a${b}`", "<a b={c}>d</a>", "x = /[/]/", "'a\\", "<T,>(x)", "#!a\n//b", "\\u{", "a?.5"} {
		f.Add(s, true)
		f.Add(s, false)
	}
	f.Fuzz(func(t *testing.T, src string, ts bool) {
		ext := ".tsx"
		if ts {
			ext = ".ts"
		}
		got, err := lex(src, ext)
		if err != nil {
			return
		}
		last := 1
		for _, tk := range got.toks {
			if tk.line < last || tk.line > strings.Count(src, "\n")+1 {
				t.Fatalf("token %+v after line %d", tk, last)
			}
			last = tk.line
		}
	})
}
