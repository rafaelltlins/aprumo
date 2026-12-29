package javascript

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// The names of contracts/conventions.md, J3.
var (
	testNames  = map[string]bool{"test": true, "it": true, "xit": true, "xtest": true, "fit": true}
	groupNames = map[string]bool{"describe": true, "suite": true, "xdescribe": true, "fdescribe": true}

	// modifiers may follow a test or group name, as in "test.skip"; true means
	// that the modifier takes its own arguments, as in "test.each(...)".
	modifiers = map[string]bool{
		"skip": false, "only": false, "todo": false, "concurrent": false, "sequential": false, "shuffle": false,
		"fails": false, "failing": false, "expectFailure": false,
		"each": true, "for": true, "skipIf": true, "runIf": true,
	}

	// disabledCallRe matches the text of a "//" comment that is a commented-out
	// call: "test(", "it.only(", "await test(".
	disabledCallRe = regexp.MustCompile(`^\s*(?:await\s+)?(?:test|it|xit|xtest|fit|describe|suite|xdescribe|fdescribe)(?:\.[A-Za-z]|\()`)

	// marks are the modifiers that make a test prove nothing, and the options
	// that do the same: "test.todo(...)", "test('a', { todo: true }, f)".
	modifierMarks = map[string]mark{"todo": markTodo, "fails": markFails, "failing": markFails, "expectFailure": markFails}
	optionMarks   = map[string]mark{"todo": markTodo, "fails": markFails, "expectFailure": markFails}

	// placeholderRe matches what .each and .for replace in a title.
	placeholderRe = regexp.MustCompile("%[sdifjoOcp#$%]|\\$[\\p{L}_#]")
)

// titleSeparator joins group titles and a title.
const titleSeparator = " > "

// maxTitles limits the size of all joined titles of one file. Real files stay
// far below it; without it, long group titles around many tests could exhaust
// the memory.
const maxTitles = 64 << 20

// mark says that a test proves nothing, whatever its result.
type mark uint8

const (
	markNone  mark = iota
	markTodo       // to-do
	markFails      // expected to fail
)

type callKind uint8

const (
	kindTest callKind = iota
	kindGroup
	kindSubtest // created inside a test's body
)

// call is one test, group or subtest call of a file.
type call struct {
	kind callKind
	line int // line of the called name
	// titles is the group titles and the call's own title, joined with " > ".
	// It is only meaningful when fixed is true.
	titles string
	fixed  bool // every title of the path is fixed text
	links  []core.Link
	mark   mark // its own, or that of a group around it

	at      int   // index of the token with the called name
	end     int   // index of the ")" that ends its arguments
	unfixed *call // the call of the path whose title is built at run time; nil when fixed
	comment []declared
	title   []declared
}

// scanner finds the calls of one file in its tokens.
type scanner struct {
	rel  string
	toks []token
	// pair gives, for each opening bracket or template head, the index of its
	// end; and for a "<", of the ">" that may close it as type arguments.
	pair   []int
	calls  []*call
	titles int        // bytes of joined titles so far
	err    *lineError // the problem on the earliest line so far
}

// scan returns the test, group and subtest calls of a file, in source order.
// rel is the file's repository-relative path and ext its extension.
func scan(rel, src, ext string) ([]*call, error) {
	lx, err := lex(src, ext)
	if err != nil {
		return nil, err
	}
	s := &scanner{rel: rel, toks: lx.toks, pair: pairs(lx.toks)}
	if err := s.findCalls(); err != nil {
		return nil, err
	}
	s.attachComments(lx.comments)
	for _, c := range s.calls {
		s.checkLinks(c)
	}
	if s.err != nil {
		return nil, s.err
	}
	return s.calls, nil
}

// fail records a problem; the one on the earliest line is reported.
func (s *scanner) fail(line int, msg string) {
	if s.err == nil || line < s.err.line {
		s.err = &lineError{line, msg}
	}
}

// checkLinks joins the two link forms of a test, and refuses links on calls
// that cannot carry them (contracts/conventions.md, J2). Malformed links are
// only refused on tests, where they are reported as orphan tests.
func (s *scanner) checkLinks(c *call) {
	if c.kind != kindTest {
		if d := firstValid(c.title); d != nil {
			s.fail(d.link.Where.Line, s.misplaced(`"[`+d.link.Raw+`]" is in the title of `, c))
		}
		if d := firstValid(c.comment); d != nil {
			s.fail(d.link.Where.Line, s.misplaced(`"// Spec:" is on `, c))
		}
		return
	}
	if len(c.comment)+len(c.title) == 0 {
		return
	}
	switch u := c.unfixed; {
	case u == c:
		s.fail(c.line, "a linked test needs a fixed title; this title is built at run time")
		return
	case u != nil:
		s.fail(u.line, fmt.Sprintf("a linked test needs a fixed title; the title of this group, around the linked test on line %d, is built at run time", c.line))
		return
	}
	links, mismatch := joinForms(c.comment, c.title)
	if mismatch != "" {
		s.fail(c.line, mismatch)
	}
	c.links = links
}

// linkPlaces ends the messages about a link in the wrong place.
const linkPlaces = "; links go right above a test or in its title"

func (s *scanner) misplaced(start string, c *call) string {
	if c.kind == kindSubtest {
		return start + "a subtest; link the test that contains it, or use a group of tests"
	}
	return start + s.nameAt(c.at) + ", which is not a test" + linkPlaces
}

// nameAt returns the name at token i with its members: "describe.only".
func (s *scanner) nameAt(i int) string {
	if s.toks[i].kind != tokIdent {
		return "a statement"
	}
	name := s.toks[i].text
	for n := 0; n < 3 && s.is(i+1, ".") && i+2 < len(s.toks) && s.toks[i+2].kind == tokIdent; n++ {
		i += 2
		name += "." + s.toks[i].text
	}
	return name
}

func firstValid(ds []declared) *declared {
	for i := range ds {
		if ds[i].link.Key != "" {
			return &ds[i]
		}
	}
	return nil
}

// pairs matches brackets, templates and type arguments. The lexer has already
// checked that brackets are balanced.
func pairs(toks []token) []int {
	pair := make([]int, len(toks))
	type open struct {
		at     int
		angles int // how many "<" were waiting when it was opened
	}
	var stack []open
	var angles []int
	for i, t := range toks {
		pair[i] = -1
		switch {
		case t.kind == tokTemplateHead, t.is("("), t.is("["), t.is("{"), t.is("${"):
			stack = append(stack, open{i, len(angles)})
		case t.kind == tokTemplateTail, t.is(")"), t.is("]"), t.is("}"), t.is("$}"):
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			pair[top.at] = i
			angles = angles[:top.angles] // a "<" inside brackets ends with them
		case t.is("<"):
			angles = append(angles, i)
		case t.is(">"):
			base := 0
			if len(stack) > 0 {
				base = stack[len(stack)-1].angles
			}
			if len(angles) > base {
				pair[angles[len(angles)-1]] = i
				angles = angles[:len(angles)-1]
			}
		}
	}
	return pair
}

// is reports whether token i exists and is the given operator or bracket.
func (s *scanner) is(i int, p string) bool { return i >= 0 && i < len(s.toks) && s.toks[i].is(p) }

// findCalls records every call, with its titles joined to those around it.
func (s *scanner) findCalls() error {
	type around struct {
		end int
		c   *call
	}
	var open []around // the calls whose arguments hold token i
	for i := 0; i < len(s.toks); i++ {
		for len(open) > 0 && open[len(open)-1].end <= i {
			open = open[:len(open)-1]
		}
		var parent *call
		if len(open) > 0 {
			parent = open[len(open)-1].c
		}
		inTest := parent != nil && parent.kind != kindGroup
		found, ok := s.callAt(i, inTest)
		if !ok {
			continue
		}
		args := found.args
		c := &call{kind: found.kind, line: s.toks[i].line, at: i, end: s.pair[args], mark: found.mark}
		if c.mark == markNone {
			c.mark = s.markInOptions(args)
		}
		if c.mark == markNone && parent != nil {
			c.mark = parent.mark
		}
		if inTest {
			c.kind = kindSubtest
		}
		title, fixed := s.titleAt(args+1, s.pair[args])
		if found.table && placeholderRe.MatchString(title) {
			fixed = false
		}
		c.title = s.linksInTitle(args+1, c.end)
		switch {
		case parent != nil && !parent.fixed:
			c.unfixed = parent.unfixed
		case !fixed:
			c.unfixed = c
		}
		c.fixed = c.unfixed == nil
		if c.fixed {
			c.titles = title
			if parent != nil {
				c.titles = parent.titles + titleSeparator + title
			}
			if s.titles += len(c.titles); s.titles > maxTitles {
				return &lineError{c.line, "the titles of this file are too long"}
			}
		}
		s.calls = append(s.calls, c)
		open = append(open, around{s.pair[args], c})
		i = args // go on inside the arguments
	}
	return nil
}

// found is what callAt recognizes.
type found struct {
	kind  callKind
	args  int  // index of the "(" before the title
	table bool // .each or .for repeats the call
	mark  mark // from a modifier
}

// callAt recognizes a call whose name is token i.
func (s *scanner) callAt(i int, inTest bool) (f found, ok bool) {
	t := s.toks[i]
	if t.kind != tokIdent {
		return f, false
	}
	if s.is(i-1, ".") || s.is(i-1, "?.") {
		// "t.test('name', fn)" makes a subtest; "/re/.test(x)" does not.
		if !inTest || t.text != "test" || i < 2 || s.toks[i-2].kind != tokIdent || !s.is(i+1, "(") || !s.hasTwoArguments(i+1) {
			return f, false
		}
		return found{kind: kindSubtest, args: i + 1}, true
	}
	switch {
	case testNames[t.text]:
		f.kind = kindTest
	case groupNames[t.text]:
		f.kind = kindGroup
	default:
		return f, false
	}
	if i > 0 && s.toks[i-1].kind == tokIdent && (s.toks[i-1].text == "function" || s.toks[i-1].text == "new") {
		return f, false
	}

	j := i + 1
	for s.is(j, ".") && j+1 < len(s.toks) && s.toks[j+1].kind == tokIdent {
		name := s.toks[j+1].text
		withArgs, known := modifiers[name]
		if !known {
			return f, false
		}
		j += 2
		if f.mark == markNone {
			f.mark = modifierMarks[name]
		}
		if !withArgs {
			continue
		}
		f.table = f.table || name == "each" || name == "for"
		j = s.afterTypeArguments(j)
		switch {
		case s.is(j, "("), j < len(s.toks) && s.toks[j].kind == tokTemplateHead:
			j = s.pair[j] + 1
		case j < len(s.toks) && s.toks[j].kind == tokTemplate:
			j++
		default:
			return f, false
		}
	}
	j = s.afterTypeArguments(j)
	if !s.is(j, "(") {
		return f, false
	}
	// "test() {" on one line defines a method or function.
	if end := s.pair[j]; s.is(end+1, "{") && s.toks[end+1].line == s.toks[end].line {
		return f, false
	}
	f.args = j
	return f, true
}

// markInOptions reads the marks in an options object, an argument after the
// title. An option written as false does not count; any other value does, also a
// condition. Options held in a variable cannot be seen.
func (s *scanner) markInOptions(args int) mark {
	for i := args + 1; i < s.pair[args]; i++ {
		if s.is(i, "{") && s.is(i-1, ",") {
			for k := i + 1; k < s.pair[i]; k++ {
				if t := s.toks[k]; (t.kind == tokIdent || t.kind == tokString) && (k == i+1 || s.is(k-1, ",")) {
					off := s.is(k+1, ":") && s.toks[k+2].kind == tokIdent && s.toks[k+2].text == "false" && (s.is(k+3, ",") || s.is(k+3, "}"))
					if m := optionMarks[t.text]; m != markNone && !off && (s.is(k+1, ":") || s.is(k+1, ",") || s.is(k+1, "}")) {
						return m
					}
				}
				k = s.skipBrackets(k)
			}
		}
		i = s.skipBrackets(i)
	}
	return markNone
}

// skipBrackets returns the end of the bracket or template that starts at token
// i, or i itself.
func (s *scanner) skipBrackets(i int) int {
	if t := s.toks[i]; t.kind == tokTemplateHead || t.is("(") || t.is("[") || t.is("{") || t.is("${") {
		return s.pair[i]
	}
	return i
}

func (s *scanner) afterTypeArguments(i int) int {
	if s.is(i, "<") && s.pair[i] >= 0 {
		return s.pair[i] + 1
	}
	return i
}

// hasTwoArguments reports whether the call with its "(" at i starts with a
// piece of text followed by another argument.
func (s *scanner) hasTwoArguments(i int) bool {
	j := i + 1
	switch s.toks[j].kind {
	case tokTemplateHead:
		j = s.pair[j]
	case tokString, tokTemplate:
	default:
		return false
	}
	return s.is(j+1, ",") || s.is(j+1, "+")
}

// titleAt reads the first argument, between tokens i and end. ok is false when
// it is not fixed text: strings and plain templates, joined with "+".
func (s *scanner) titleAt(i, end int) (title string, ok bool) {
	var b strings.Builder
	for ; i < end; i += 2 {
		switch t := s.toks[i]; t.kind {
		case tokString, tokTemplate:
			decode(&b, t.text, t.kind == tokTemplate)
		default:
			return b.String(), false
		}
		if i+1 == end || s.is(i+1, ",") {
			return b.String(), true
		}
		if !s.is(i+1, "+") {
			break
		}
	}
	return b.String(), false
}

// linksInTitle reads the links in the text of the first argument, between
// tokens i and end, also when the title is built at run time. A fixed title is
// read as a whole, or as the pieces that "+" joins.
func (s *scanner) linksInTitle(i, end int) []declared {
	where := core.Location{Path: s.rel, Line: s.toks[i].line}
	if title, fixed := s.titleAt(i, end); fixed {
		return titleLinks(title, where)
	}
	var out []declared
	for ; i < end && !s.is(i, ","); i++ {
		switch t := s.toks[i]; {
		case t.kind == tokString, t.kind == tokTemplate, t.kind == tokTemplateText:
			var b strings.Builder
			decode(&b, t.text, t.kind != tokString)
			out = append(out, titleLinks(b.String(), where)...)
		case t.is("("), t.is("["), t.is("{"), t.is("${"):
			i = s.pair[i]
		}
	}
	return out
}

// decode writes the value of a string's or template's source text to b.
func decode(b *strings.Builder, raw string, template bool) {
	if template {
		raw = strings.ReplaceAll(raw, "\r\n", "\n")
	}
	for {
		i := strings.IndexByte(raw, '\\')
		if i < 0 || i+1 == len(raw) {
			b.WriteString(raw)
			return
		}
		b.WriteString(raw[:i])
		raw = raw[i+1:]
		r, n := utf8.DecodeRuneInString(raw)
		switch r {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'v':
			b.WriteByte('\v')
		case '0':
			b.WriteByte(0)
		case '\n', 0x2028, 0x2029: // a line continuation adds nothing
		case '\r':
			if strings.HasPrefix(raw, "\r\n") {
				n = 2
			}
		case 'x', 'u':
			v, size, ok := escape(raw)
			if !ok {
				b.WriteRune(r)
				break
			}
			n = size
			// Characters above U+FFFF may be written as two \u escapes.
			if utf16.IsSurrogate(v) && strings.HasPrefix(raw[n:], `\u`) {
				if low, size, ok := escape(raw[n+1:]); ok && utf16.DecodeRune(v, low) != utf8.RuneError {
					v = utf16.DecodeRune(v, low)
					n += 1 + size
				}
			}
			b.WriteRune(v)
		default:
			b.WriteString(raw[:n])
		}
		raw = raw[n:]
	}
}

// escape reads "xHH", "uHHHH" or "u{H...}" at the start of s.
func escape(s string) (v rune, size int, ok bool) {
	digits := ""
	switch {
	case strings.HasPrefix(s, "u{"):
		e := strings.IndexByte(s, '}')
		if e < 0 || e > 10 {
			return 0, 0, false
		}
		digits, size = s[2:e], e+1
	case s[0] == 'x' && len(s) >= 3:
		digits, size = s[1:3], 3
	case s[0] == 'u' && len(s) >= 5:
		digits, size = s[1:5], 5
	default:
		return 0, 0, false
	}
	n, err := strconv.ParseUint(digits, 16, 32)
	return rune(n), size, err == nil && n <= utf8.MaxRune
}

// block is a run of "//" comments on consecutive lines, alone on their lines.
type block struct {
	last  int // line of the last comment
	links []declared
}

// attachComments gives the links of each comment block to the call in the
// statement that starts on the next line.
func (s *scanner) attachComments(comments []comment) {
	var blocks []block
	starts := map[int]bool{} // lines right below a comment block
	for i := 0; i < len(comments); i++ {
		if !comments[i].own {
			continue
		}
		b := block{last: comments[i].line}
		for ; ; i++ {
			c := comments[i]
			b.last = c.line
			if disabledCallRe.MatchString(c.text) {
				b.links = nil // they belong to the disabled call
			} else if d, ok := commentLink(c.text, core.Location{Path: s.rel, Line: c.line}); ok {
				b.links = append(b.links, d)
			}
			if i+1 == len(comments) || !comments[i+1].own || comments[i+1].line != c.line+1 {
				break
			}
		}
		blocks = append(blocks, b)
		starts[b.last+1] = true
	}

	callAt := map[int]*call{}
	for _, c := range s.calls {
		callAt[c.at] = c
	}
	next, test := 0, 0 // positions in s.toks and s.calls
	for _, b := range blocks {
		for next < len(s.toks) && s.toks[next].line <= b.last {
			next++
		}
		if len(b.links) == 0 || next == len(s.toks) || s.toks[next].line != b.last+1 {
			continue
		}
		if c := s.callInStatement(next, callAt, starts); c != nil {
			c.comment = b.links
			continue
		}
		// Inside a test's body only a subtest can be mistaken for a test.
		for test < len(s.calls) && (s.calls[test].kind != kindTest || s.calls[test].end < next) {
			test++
		}
		inTest := test < len(s.calls) && s.calls[test].at < next
		if t := s.toks[next]; inTest || t.is(")") || t.is("]") || t.is("}") || t.is("$}") {
			continue
		}
		if d := firstValid(b.links); d != nil {
			s.fail(d.link.Where.Line, `"// Spec:" is on `+s.nameAt(next)+", which is not a test"+linkPlaces)
		}
	}
}

// callInStatement returns the first call of the statement that starts at token
// i, not looking inside brackets; nil if there is none.
func (s *scanner) callInStatement(i int, callAt map[int]*call, starts map[int]bool) *call {
	for k := i; k < len(s.toks); k++ {
		t := s.toks[k]
		if k > i && s.startsStatement(k) || k > i && t.line != s.toks[k-1].line && starts[t.line] {
			return nil
		}
		if c := callAt[k]; c != nil {
			return c
		}
		switch {
		case t.is(";"), t.is(")"), t.is("]"), t.is("}"), t.is("$}"):
			return nil
		case t.kind == tokTemplateHead, t.is("("), t.is("["), t.is("{"):
			k = s.pair[k]
		}
	}
	return nil
}

// continues lists the names that go on with an expression on the next line.
var continues = map[string]bool{"in": true, "instanceof": true, "of": true, "as": true, "satisfies": true}

// startsStatement reports whether token k > 0 begins a statement without a ";"
// before it: after a block, or on a new line after a complete expression.
func (s *scanner) startsStatement(k int) bool {
	prev, t := s.toks[k-1], s.toks[k]
	if prev.is("}") && !prev.operand {
		return true
	}
	if !prev.operand || prev.line == t.line {
		return false
	}
	return t.is("{") || t.kind != tokPunct && !continues[t.text]
}
