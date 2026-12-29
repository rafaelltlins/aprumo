package javascript

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxDepth limits how deeply brackets, templates and JSX elements may nest, so
// hostile input cannot exhaust memory (research R4).
const maxDepth = 1000

type tokenKind uint8

const (
	tokIdent        tokenKind = iota // names and keywords
	tokPunct                         // one operator or bracket; "${" and "$}" surround code inside templates and JSX
	tokString                        // text is the raw content, without quotes
	tokTemplate                      // a template without substitutions; text is the raw content
	tokTemplateHead                  // start of a template with substitutions
	tokTemplateText                  // raw text of such a template, between substitutions; left out when empty
	tokTemplateTail                  // end of a template with substitutions
	tokNumber
	tokRegex
	tokJSX // end of a JSX element
)

type token struct {
	kind tokenKind
	text string
	line int
	// operand is true when the token ends an expression: a "/" after it is a
	// division and a "<" a comparison or type arguments.
	operand bool
}

// is reports whether t is the given operator or bracket.
func (t token) is(p string) bool { return t.kind == tokPunct && t.text == p }

// comment is a "//" comment. own is true when nothing else is on its line.
type comment struct {
	line int
	text string // after the "//", without the line end
	own  bool
}

// lexed is a file split into tokens. Line comments are kept apart; block
// comments cannot hold links and are dropped.
type lexed struct {
	toks     []token
	comments []comment
}

// lineError is a problem on one line of a file.
type lineError struct {
	line int
	msg  string
}

func (e *lineError) Error() string { return fmt.Sprintf("%d: %s", e.line, e.msg) }

// frame is one open construct. The top of the stack decides how the next
// characters are read.
type frame struct {
	kind frameKind
	line int
	// flag means, for a "(", that it belongs to if, while, for or with; for a
	// "{", that it starts an object; for a template, that it has substitutions.
	flag bool
	head int // for a template, the index of its first token
}

type frameKind uint8

const (
	inParen    frameKind = iota // code, up to ")"
	inBracket                   // code, up to "]"
	inBrace                     // code, up to "}"
	inSubst                     // code inside "${...}" of a template or "{...}" of JSX
	inTemplate                  // template text
	inTag                       // JSX, between "<" and ">"
	inChildren                  // JSX text, between the tags
)

type lexer struct {
	src       string
	i         int
	line      int
	lineStart int
	out       lexed
	stack     []frame
	err       error

	jsx, tsx bool
	closing  map[string]int // last position of "</name", built when first needed
}

// lex splits a file into tokens. ext is its extension, in lower case.
func lex(src, ext string) (lexed, error) {
	ts := ext == ".ts" || ext == ".mts" || ext == ".cts"
	l := &lexer{src: strings.TrimPrefix(src, "\ufeff"), line: 1, jsx: !ts, tsx: ext == ".tsx"}
	if strings.HasPrefix(l.src, "#!") {
		l.advance(l.lineEnd())
	}
	for l.err == nil && l.i < len(l.src) {
		switch l.top().kind {
		case inTemplate:
			l.templateText()
		case inTag:
			l.tag()
		case inChildren:
			l.children()
		default:
			l.code()
		}
	}
	if l.err == nil && len(l.stack) > 0 {
		l.failOpen()
	}
	if l.err != nil {
		return lexed{}, l.err
	}
	return l.out, nil
}

func (l *lexer) top() frame {
	if len(l.stack) == 0 {
		return frame{kind: inBrace} // the top level is read as code
	}
	return l.stack[len(l.stack)-1]
}

func (l *lexer) push(f frame) {
	if len(l.stack) >= maxDepth {
		l.fail(l.line, fmt.Sprintf("nested more than %d levels", maxDepth))
		return
	}
	f.line = l.line
	l.stack = append(l.stack, f)
}

func (l *lexer) pop() { l.stack = l.stack[:len(l.stack)-1] }

func (l *lexer) fail(line int, msg string) {
	if l.err == nil {
		l.err = &lineError{line, msg}
	}
}

// failOpen reports the construct the end of the file cut: the innermost
// template or JSX element, or else the innermost bracket.
func (l *lexer) failOpen() {
	for i := len(l.stack) - 1; i >= 0; i-- {
		switch f := l.stack[i]; f.kind {
		case inTemplate:
			l.fail(f.line, "unterminated template")
			return
		case inTag, inChildren:
			l.fail(f.line, "unterminated JSX element")
			return
		}
	}
	f := l.top()
	l.fail(f.line, "'"+map[frameKind]string{inParen: "(", inBracket: "[", inBrace: "{"}[f.kind]+"' is never closed")
}

// advance moves to position to and keeps the line count.
func (l *lexer) advance(to int) {
	if to > len(l.src) {
		to = len(l.src)
	}
	part := l.src[l.i:to]
	if n := strings.Count(part, "\n"); n > 0 {
		l.line += n
		l.lineStart = l.i + strings.LastIndexByte(part, '\n') + 1
	}
	l.i = to
}

func (l *lexer) lineEnd() int {
	if e := strings.IndexByte(l.src[l.i:], '\n'); e >= 0 {
		return l.i + e
	}
	return len(l.src)
}

func (l *lexer) has(prefix string) bool { return strings.HasPrefix(l.src[l.i:], prefix) }

func (l *lexer) add(k tokenKind, text string, line int, operand bool) {
	l.out.toks = append(l.out.toks, token{k, text, line, operand})
}

// last returns the nth token from the end (1 is the last), or a zero token.
func (l *lexer) last(n int) token {
	if len(l.out.toks) < n {
		return token{kind: tokPunct}
	}
	return l.out.toks[len(l.out.toks)-n]
}

func isNamePart(r rune) bool {
	return r == '_' || r == '$' || r == '#' || r == 0x200c || r == 0x200d ||
		unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// expressionKeywords may be followed by an expression, unlike other names.
var expressionKeywords = map[string]bool{
	"await": true, "case": true, "default": true, "delete": true, "do": true, "else": true,
	"extends": true, "in": true, "instanceof": true, "new": true, "of": true, "return": true,
	"throw": true, "typeof": true, "void": true, "yield": true,
}

// code reads one token, comment or run of spaces.
func (l *lexer) code() {
	c := l.src[l.i]
	next := byte(0)
	if l.i+1 < len(l.src) {
		next = l.src[l.i+1]
	}
	switch {
	case c == ' ' || c >= '\t' && c <= '\r':
		l.advance(l.i + 1)
	case c == '/' && next == '/':
		l.lineComment()
	case c == '/' && next == '*':
		l.blockComment()
	case c == '\'' || c == '"':
		l.str(c)
	case c == '`':
		l.push(frame{kind: inTemplate, head: len(l.out.toks)})
		l.add(tokTemplateHead, "", l.line, false)
		l.i++
	case c == '/' && !l.last(1).operand:
		l.regex()
	case c == '<' && l.jsx && !l.last(1).operand && l.startsJSX():
		l.push(frame{kind: inTag})
		l.i++
	case isDigit(c) || c == '.' && isDigit(next):
		l.number()
	default:
		r, n := utf8.DecodeRuneInString(l.src[l.i:])
		switch {
		case isNamePart(r) || r == '\\':
			l.name()
		case unicode.IsSpace(r) || r == 0xfeff:
			l.advance(l.i + n)
		default:
			l.punct(n)
		}
	}
}

func (l *lexer) lineComment() {
	own := strings.TrimSpace(l.src[l.lineStart:l.i]) == ""
	end := l.lineEnd()
	text := strings.TrimSuffix(l.src[l.i+2:end], "\r")
	l.out.comments = append(l.out.comments, comment{l.line, text, own})
	l.advance(end)
}

func (l *lexer) blockComment() {
	e := strings.Index(l.src[l.i+2:], "*/")
	if e < 0 {
		l.fail(l.line, "unterminated comment")
		return
	}
	l.advance(l.i + 2 + e + 2)
}

func (l *lexer) str(quote byte) {
	line, start := l.line, l.i+1
	for i := start; i < len(l.src); i++ {
		switch l.src[i] {
		case quote:
			l.advance(i + 1)
			l.add(tokString, l.src[start:i], line, true)
			return
		case '\\':
			i++
			if i+1 < len(l.src) && l.src[i] == '\r' && l.src[i+1] == '\n' {
				i++
			}
		case '\n':
			l.fail(line, "unterminated string")
			return
		}
	}
	l.fail(line, "unterminated string")
}

// templateText reads template text up to its end or the next "${".
func (l *lexer) templateText() {
	for i := l.i; i < len(l.src); i++ {
		switch {
		case l.src[i] == '\\':
			i++
		case l.src[i] == '`':
			f := l.top()
			if f.flag {
				l.templatePart(i)
				l.advance(i + 1)
				l.add(tokTemplateTail, "", l.line, true)
			} else {
				head := &l.out.toks[f.head]
				head.kind, head.operand = tokTemplate, true
				// The text starts right after the "`", which is where l.i still is.
				head.text = l.src[l.i:i]
				l.advance(i + 1)
			}
			l.pop()
			return
		case l.src[i] == '$' && i+1 < len(l.src) && l.src[i+1] == '{':
			l.stack[len(l.stack)-1].flag = true
			l.templatePart(i)
			l.advance(i + 1)
			l.openSubst()
			return
		}
	}
	l.advance(len(l.src))
}

// templatePart records the template text between l.i and end.
func (l *lexer) templatePart(end int) {
	if end > l.i {
		l.add(tokTemplateText, l.src[l.i:end], l.line, false)
	}
}

// openSubst starts code inside a template or JSX; l.i is at the "{".
func (l *lexer) openSubst() {
	l.push(frame{kind: inSubst})
	l.add(tokPunct, "${", l.line, false)
	l.i++
}

func (l *lexer) regex() {
	class := false
	for i := l.i + 1; i < len(l.src) && l.src[i] != '\n'; i++ {
		switch c := l.src[i]; {
		case c == '\\' && i+1 < len(l.src) && l.src[i+1] != '\n':
			i++
		case c == '[':
			class = true
		case c == ']':
			class = false
		case c == '/' && !class:
			for i++; i < len(l.src) && (l.src[i] >= 'a' && l.src[i] <= 'z'); i++ {
			}
			l.add(tokRegex, l.src[l.i:i], l.line, true)
			l.i = i
			return
		}
	}
	l.fail(l.line, "unterminated regular expression")
}

func (l *lexer) number() {
	start := l.i
	hex := l.has("0x") || l.has("0X")
	for l.i < len(l.src) {
		c := l.src[l.i]
		sign := (c == '+' || c == '-') && !hex && l.i > start && (l.src[l.i-1] == 'e' || l.src[l.i-1] == 'E')
		if !sign && c != '.' && c != '_' && !isDigit(c) && (c|0x20 < 'a' || c|0x20 > 'z') {
			break
		}
		l.i++
	}
	l.add(tokNumber, l.src[start:l.i], l.line, true)
}

func (l *lexer) name() {
	start := l.i
	for l.i < len(l.src) {
		r, n := utf8.DecodeRuneInString(l.src[l.i:])
		if l.has(`\u{`) {
			if e := strings.IndexAny(l.src[l.i:], "}\n"); e > 0 && l.src[l.i+e] == '}' {
				l.i += e + 1
				continue
			}
		}
		if !isNamePart(r) && r != '\\' {
			break
		}
		l.i += n
	}
	text := l.src[start:l.i]
	property := l.last(1).is(".") || l.last(1).is("?.")
	l.add(tokIdent, text, l.line, property || !expressionKeywords[text])
}

// objectBefore lists the operators after which a "{" starts an object.
var objectBefore = map[string]bool{
	"(": true, "[": true, ",": true, "=": true, "?": true, ":": true, "&": true, "|": true,
	"+": true, "-": true, "*": true, "!": true, "~": true, "...": true, "${": true,
}

// punct reads an operator or bracket; n is the size of its first character.
func (l *lexer) punct(n int) {
	for _, p := range [...]string{"...", "=>", "?.", "++", "--"} {
		if l.has(p) {
			// "a?.5:1" is a condition followed by a number.
			if p != "?." || l.i+2 >= len(l.src) || !isDigit(l.src[l.i+2]) {
				n = len(p)
			}
			break
		}
	}
	text := l.src[l.i : l.i+n]
	prev := l.last(1)
	operand := false
	switch text {
	case "(":
		control := false
		if prev.kind == tokIdent && !l.last(2).is(".") && !l.last(2).is("?.") {
			switch prev.text {
			case "if", "while", "for", "with":
				control = true
			case "await":
				control = l.last(2).kind == tokIdent && l.last(2).text == "for"
			}
		}
		l.push(frame{kind: inParen, flag: control})
	case "[":
		l.push(frame{kind: inBracket})
	case "{":
		object := prev.kind == tokPunct && objectBefore[prev.text]
		if prev.kind == tokIdent && !prev.operand {
			object = prev.text != "do" && prev.text != "else"
		}
		l.push(frame{kind: inBrace, flag: object})
	case ")", "]", "}":
		f := l.top()
		if text == "}" && f.kind == inSubst {
			l.pop()
			l.add(tokPunct, "$}", l.line, true)
			l.i++
			return
		}
		want := map[string]frameKind{")": inParen, "]": inBracket, "}": inBrace}[text]
		if len(l.stack) == 0 || f.kind != want {
			l.fail(l.line, "unexpected '"+text+"'")
			return
		}
		l.pop()
		operand = text == "]" || text == ")" && !f.flag || text == "}" && f.flag
	case "++", "--":
		operand = true
	case "!": // a non-null assertion ("a!") ends an expression, a negation does not
		operand = prev.operand && prev.line == l.line
	}
	l.add(tokPunct, text, l.line, operand)
	l.i += n
}

// startsJSX tells a JSX element from a generic function at a "<" where an
// expression begins.
func (l *lexer) startsJSX() bool {
	rest := l.src[l.i+1:]
	if strings.HasPrefix(rest, ">") {
		return true
	}
	name := tagName(rest)
	if name == "" {
		return false
	}
	if !l.tsx {
		return true
	}
	after := strings.TrimLeft(rest[len(name):], " \t\r\n")
	switch {
	case name == "const", strings.HasPrefix(after, ","), strings.HasPrefix(after, "="):
		return false
	case strings.HasPrefix(after, "extends") && tagName(after) == "extends":
		return false
	case strings.HasPrefix(after, ">"):
		// "<T>(x: T) => T" is a type; an element has a closing tag further on.
		return l.closingTag(name) > l.i
	}
	return true
}

// tagName returns the name at the start of s, dots included; "" if none.
func tagName(s string) string {
	for i, r := range s {
		if !isNamePart(r) && (i == 0 || r != '.' && r != '-' && r != ':') || i == 0 && unicode.IsDigit(r) {
			return s[:i]
		}
	}
	return s
}

// closingTag returns the last position of "</name", or -1.
func (l *lexer) closingTag(name string) int {
	if l.closing == nil {
		l.closing = map[string]int{}
		for i := 0; ; {
			e := strings.Index(l.src[i:], "</")
			if e < 0 {
				break
			}
			i += e + 2
			l.closing[tagName(l.src[i:])] = i
		}
	}
	if p, ok := l.closing[name]; ok {
		return p
	}
	return -1
}

// tag reads one piece of a JSX tag, after its "<".
func (l *lexer) tag() {
	c := l.src[l.i]
	switch {
	case c == '"' || c == '\'':
		e := strings.IndexByte(l.src[l.i+1:], c)
		if e < 0 {
			l.failOpen()
			return
		}
		l.advance(l.i + e + 2)
	case c == '{':
		l.openSubst()
	case l.has("//"):
		l.advance(l.lineEnd())
	case l.has("/*"):
		l.blockComment()
	case l.has("/>"):
		l.i += 2
		l.endElement()
	case l.has("=<"):
		l.i++
		l.push(frame{kind: inTag})
		l.i++
	case c == '<':
		l.tagTypeArguments()
	case c == '>':
		l.i++
		l.stack[len(l.stack)-1].kind = inChildren
	default:
		l.advance(l.i + 1)
	}
}

// tagTypeArguments skips the "<string>" of "<Table<string> ...>".
func (l *lexer) tagTypeArguments() {
	depth := 0
	for i := l.i; i < len(l.src); i++ {
		switch l.src[i] {
		case '<':
			depth++
		case '>':
			if l.src[i-1] == '=' { // the arrow of a function type
				continue
			}
			if depth--; depth == 0 {
				l.advance(i + 1)
				return
			}
		}
	}
	l.advance(len(l.src))
}

// children reads JSX text up to the next tag or code.
func (l *lexer) children() {
	e := strings.IndexAny(l.src[l.i:], "<{")
	if e < 0 {
		l.advance(len(l.src))
		return
	}
	l.advance(l.i + e)
	switch {
	case l.src[l.i] == '{':
		l.openSubst()
	case l.has("</"):
		e := strings.IndexByte(l.src[l.i:], '>')
		if e < 0 {
			l.failOpen()
			return
		}
		l.advance(l.i + e + 1)
		l.endElement()
	default:
		l.push(frame{kind: inTag})
		l.i++
	}
}

func (l *lexer) endElement() {
	l.pop()
	l.add(tokJSX, "", l.line, true)
}
