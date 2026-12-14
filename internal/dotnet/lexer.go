package dotnet

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// tokenKind classifies the tokens the scanner cares about.
type tokenKind int

const (
	tokIdent  tokenKind = iota // identifiers and keywords
	tokPunct                   // punctuation and operators
	tokString                  // any string literal
	tokOther                   // numbers and character literals
)

// token is one lexical element of C# source.
type token struct {
	kind tokenKind
	text string // identifier or punctuation text; empty for strings
	line int    // 1-based line where the token starts
	// For tokString: literal is true for plain (non-interpolated) strings, and
	// value holds their decoded content.
	literal bool
	value   string
}

func (t token) is(kind tokenKind, text string) bool { return t.kind == kind && t.text == text }

// lexer turns C# source into tokens. It skips comments, preprocessor lines and
// the inside of every string form, so text in them never looks like code.
type lexer struct {
	src  string
	pos  int
	line int
	toks []token
}

// lex tokenizes src. Errors carry the 1-based line where the problem starts.
func lex(src string) ([]token, error) {
	lx := &lexer{src: src, line: 1}
	if err := lx.run(); err != nil {
		return nil, err
	}
	return lx.toks, nil
}

type lexError struct {
	line int
	msg  string
}

func (e lexError) Error() string { return fmt.Sprintf("%d: %s", e.line, e.msg) }

func (lx *lexer) peek(off int) byte {
	if lx.pos+off < len(lx.src) {
		return lx.src[lx.pos+off]
	}
	return 0
}

// advance moves forward n bytes, counting newlines.
func (lx *lexer) advance(n int) {
	end := lx.pos + n
	if end > len(lx.src) {
		end = len(lx.src)
	}
	lx.line += strings.Count(lx.src[lx.pos:end], "\n")
	lx.pos = end
}

func (lx *lexer) emit(t token) { lx.toks = append(lx.toks, t) }

func (lx *lexer) run() error {
	atLineStart := true
	for lx.pos < len(lx.src) {
		c := lx.src[lx.pos]
		switch {
		case c == '\n':
			lx.advance(1)
			atLineStart = true
			continue
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			lx.advance(1)
			continue
		case c == '#' && atLineStart:
			lx.skipLine() // preprocessor directive: #region, #if, #nullable...
		case c == '/' && lx.peek(1) == '/':
			lx.skipLine()
		case c == '/' && lx.peek(1) == '*':
			if err := lx.skipBlockComment(); err != nil {
				return err
			}
		case c == '"' || (c == '@' && lx.peek(1) == '"') || c == '$' || (c == '@' && lx.peek(1) == '$'):
			if err := lx.lexString(); err != nil {
				return err
			}
		case c == '\'':
			if err := lx.lexChar(); err != nil {
				return err
			}
		case c == '@' || c == '_' || isLetterAt(lx.src, lx.pos):
			lx.lexIdent()
		case c >= '0' && c <= '9':
			lx.lexNumber()
		default:
			lx.lexPunct()
		}
		atLineStart = false
	}
	return nil
}

func isLetterAt(s string, i int) bool {
	r, _ := utf8.DecodeRuneInString(s[i:])
	return unicode.IsLetter(r)
}

func isIdentRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (lx *lexer) skipLine() {
	if i := strings.IndexByte(lx.src[lx.pos:], '\n'); i >= 0 {
		lx.advance(i)
		return
	}
	lx.advance(len(lx.src) - lx.pos)
}

func (lx *lexer) skipBlockComment() error {
	start := lx.line
	i := strings.Index(lx.src[lx.pos+2:], "*/")
	if i < 0 {
		return lexError{start, "unterminated comment"}
	}
	lx.advance(i + 4)
	return nil
}

func (lx *lexer) lexIdent() {
	start, line := lx.pos, lx.line
	if lx.src[lx.pos] == '@' { // verbatim identifier: @class
		lx.pos++
	}
	for lx.pos < len(lx.src) {
		r, size := utf8.DecodeRuneInString(lx.src[lx.pos:])
		if !isIdentRune(r) {
			break
		}
		lx.pos += size
	}
	lx.emit(token{kind: tokIdent, text: strings.TrimPrefix(lx.src[start:lx.pos], "@"), line: line})
}

func (lx *lexer) lexNumber() {
	line := lx.line
	for lx.pos < len(lx.src) {
		c := lx.src[lx.pos]
		if c == '.' && lx.pos+1 < len(lx.src) && lx.src[lx.pos+1] >= '0' && lx.src[lx.pos+1] <= '9' {
			lx.pos++
			continue
		}
		if !(c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			break
		}
		lx.pos++
	}
	lx.emit(token{kind: tokOther, line: line})
}

func (lx *lexer) lexPunct() {
	line := lx.line
	two := ""
	if lx.pos+1 < len(lx.src) {
		two = lx.src[lx.pos : lx.pos+2]
	}
	switch two {
	case "::", "=>":
		lx.pos += 2
		lx.emit(token{kind: tokPunct, text: two, line: line})
		return
	}
	_, size := utf8.DecodeRuneInString(lx.src[lx.pos:])
	lx.emit(token{kind: tokPunct, text: lx.src[lx.pos : lx.pos+size], line: line})
	lx.pos += size
}

func (lx *lexer) lexChar() error {
	line := lx.line
	i := lx.pos + 1
	for i < len(lx.src) {
		switch lx.src[i] {
		case '\\':
			i += 2
			continue
		case '\'':
			lx.advance(i + 1 - lx.pos)
			lx.emit(token{kind: tokOther, line: line})
			return nil
		case '\n':
			return lexError{line, "unterminated character literal"}
		}
		i++
	}
	return lexError{line, "unterminated character literal"}
}

// lexString reads any string form at the current position: "..." (regular),
// @"..." (verbatim), $"..." / $@"..." / @$"..." (interpolated) and
// """...""" / $"""...""" (raw, with any number of quotes and dollars).
func (lx *lexer) lexString() error {
	line := lx.line
	end, literal, value, err := scanString(lx.src, lx.pos, line)
	if err != nil {
		return err
	}
	lx.advance(end - lx.pos)
	// UTF-8 string literal suffix: "abc"u8
	if strings.HasPrefix(lx.src[lx.pos:], "u8") || strings.HasPrefix(lx.src[lx.pos:], "U8") {
		lx.advance(2)
	}
	lx.emit(token{kind: tokString, line: line, literal: literal, value: value})
	return nil
}

// scanString parses the string starting at src[start] and returns the index just
// after it, whether it is a plain literal, and its decoded value (for literals).
func scanString(src string, start, line int) (end int, literal bool, value string, err error) {
	i := start
	dollars, verbatim := 0, false
	for i < len(src) && (src[i] == '$' || src[i] == '@') {
		if src[i] == '$' {
			dollars++
		} else {
			verbatim = true
		}
		i++
	}
	if i >= len(src) || src[i] != '"' {
		return 0, false, "", lexError{line, "malformed string literal"}
	}
	quotes := 0
	for i+quotes < len(src) && src[i+quotes] == '"' {
		quotes++
	}
	switch {
	case quotes >= 3:
		return scanRaw(src, i, quotes, dollars, line)
	case quotes == 2 && !verbatim && dollars == 0:
		return i + 2, true, "", nil // empty string ""
	case verbatim:
		return scanVerbatim(src, i+1, dollars > 0, line)
	default:
		return scanRegular(src, i+1, dollars > 0, line)
	}
}

// scanRegular reads a regular or interpolated string whose content starts at i.
func scanRegular(src string, i int, interpolated bool, line int) (int, bool, string, error) {
	var b strings.Builder
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\\' && i+1 < len(src):
			b.WriteString(unescape(src[i+1]))
			i += 2
		case c == '"':
			return i + 1, !interpolated, b.String(), nil
		case c == '\n':
			return 0, false, "", lexError{line, "unterminated string"}
		case interpolated && c == '{' && i+1 < len(src) && src[i+1] == '{':
			i += 2
		case interpolated && c == '{':
			end, err := skipHole(src, i+1, line)
			if err != nil {
				return 0, false, "", err
			}
			i = end
		default:
			b.WriteByte(c)
			i++
		}
	}
	return 0, false, "", lexError{line, "unterminated string"}
}

func unescape(c byte) string {
	switch c {
	case 'n':
		return "\n"
	case 't':
		return "\t"
	case 'r':
		return "\r"
	case '0':
		return "\x00"
	default:
		return string(c) // \\ \" \' and anything else keep the character
	}
}

// scanVerbatim reads a verbatim (possibly interpolated) string whose content starts at i.
func scanVerbatim(src string, i int, interpolated bool, line int) (int, bool, string, error) {
	var b strings.Builder
	for i < len(src) {
		c := src[i]
		switch {
		case c == '"' && i+1 < len(src) && src[i+1] == '"':
			b.WriteByte('"')
			i += 2
		case c == '"':
			return i + 1, !interpolated, b.String(), nil
		case interpolated && c == '{' && i+1 < len(src) && src[i+1] == '{':
			i += 2
		case interpolated && c == '{':
			end, err := skipHole(src, i+1, line)
			if err != nil {
				return 0, false, "", err
			}
			i = end
		default:
			b.WriteByte(c)
			i++
		}
	}
	return 0, false, "", lexError{line, "unterminated string"}
}

// scanRaw reads a raw string literal opened by `quotes` quotes at src[i].
// With dollars > 0 it is interpolated: holes start with `dollars` braces.
func scanRaw(src string, i, quotes, dollars, line int) (int, bool, string, error) {
	closing := strings.Repeat(`"`, quotes)
	j := i + quotes
	contentStart := j
	for j < len(src) {
		if dollars > 0 && src[j] == '{' {
			run := 0
			for j+run < len(src) && src[j+run] == '{' {
				run++
			}
			if run >= dollars {
				end, err := skipHole(src, j+run, line)
				if err != nil {
					return 0, false, "", err
				}
				j = end
				continue
			}
			j += run
			continue
		}
		if strings.HasPrefix(src[j:], closing) {
			content := src[contentStart:j]
			end := j + quotes
			for end < len(src) && src[end] == '"' { // extra quotes belong to the content
				end++
			}
			return end, dollars == 0, rawValue(content), nil
		}
		j++
	}
	return 0, false, "", lexError{line, "unterminated string"}
}

// rawValue applies C#'s raw string rules for multi-line literals: the first and
// last lines are dropped and the closing line's indentation is removed.
func rawValue(content string) string {
	if !strings.Contains(content, "\n") {
		return content
	}
	lines := strings.Split(content, "\n")
	indent := lines[len(lines)-1]
	body := lines[1 : len(lines)-1]
	for k, l := range body {
		body[k] = strings.TrimPrefix(l, indent)
	}
	return strings.Join(body, "\n")
}

// skipHole skips an interpolation hole whose expression starts at i and returns
// the index just after its closing brace. Nested strings, chars and brackets are
// handled so braces inside them do not end the hole.
func skipHole(src string, i, line int) (int, error) {
	depth := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '"' || (c == '@' && i+1 < len(src) && src[i+1] == '"') || c == '$' && i+1 < len(src) && (src[i+1] == '"' || src[i+1] == '@' || src[i+1] == '$'):
			end, _, _, err := scanString(src, i, line)
			if err != nil {
				return 0, err
			}
			i = end
			continue
		case c == '\'':
			k := i + 1
			for k < len(src) && src[k] != '\'' {
				if src[k] == '\\' {
					k++
				}
				k++
			}
			i = k + 1
			continue
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']':
			depth--
		case c == '}':
			if depth == 0 {
				return i + 1, nil
			}
			depth--
		}
		i++
	}
	return 0, lexError{line, "unterminated interpolated string"}
}
