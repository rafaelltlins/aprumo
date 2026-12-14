package dotnet

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// linkValueRe is the well-formed Spec value: "<feature key>/<requirement ID>".
var linkValueRe = regexp.MustCompile(`^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`)

// specAttributeNames are the key/value test attributes of xUnit, NUnit and MSTest.
var specAttributeNames = map[string]bool{
	"Trait":        true, // xUnit
	"Property":     true, // NUnit
	"TestProperty": true, // MSTest
}

// typeKeywords start a type declaration whose body holds test methods.
var typeKeywords = map[string]bool{"class": true, "struct": true, "interface": true, "record": true}

// frameKind tells what a "{ ... }" block is.
type frameKind int

const (
	frameNamespace frameKind = iota
	frameType
	frameOther // method bodies, accessors, initializers, enums...
)

type frame struct {
	kind frameKind
	name string // namespace or type name
}

// attribute is one attribute of an attribute list, e.g. Trait("Spec", "001/FR-003").
type attribute struct {
	name string // last identifier of the name, without an "Attribute" suffix
	args [][]token
	line int
}

// ScanFile finds the test methods of one C# file that declare Spec links.
// relPath is used for locations and error messages.
func ScanFile(relPath, src string) ([]core.Test, error) {
	toks, err := lex(src)
	if err != nil {
		var le lexError
		if errors.As(err, &le) {
			return nil, fmt.Errorf("%s:%d: %s", relPath, le.line, le.msg)
		}
		return nil, fmt.Errorf("%s: %v", relPath, err)
	}
	s := &scanner{path: relPath, toks: toks}
	if err := s.run(); err != nil {
		return nil, err
	}
	return s.tests, nil
}

type scanner struct {
	path   string
	toks   []token
	i      int
	frames []frame
	fileNS string // file-scoped namespace, if any
	// pending declarations waiting for their "{"
	pendingNS   string
	pendingType string
	tests       []core.Test
}

func (s *scanner) errorf(line int, format string, args ...any) error {
	return fmt.Errorf("%s:%d: %s", s.path, line, fmt.Sprintf(format, args...))
}

// inDeclarationContext reports whether members (and their attributes) can appear here.
func (s *scanner) inDeclarationContext() bool {
	return len(s.frames) == 0 || s.frames[len(s.frames)-1].kind != frameOther
}

// attributeCanStart reports whether a "[" at index i begins an attribute list.
func (s *scanner) attributeCanStart(i int) bool {
	if !s.inDeclarationContext() {
		return false
	}
	if i == 0 {
		return true
	}
	prev := s.toks[i-1]
	return prev.kind == tokPunct && (prev.text == ";" || prev.text == "{" || prev.text == "}" || prev.text == "]")
}

func (s *scanner) run() error {
	for s.i < len(s.toks) {
		t := s.toks[s.i]
		switch {
		case t.is(tokIdent, "namespace") && s.inDeclarationContext():
			s.i++
			s.pendingNS = s.readDottedName()
			continue
		case t.kind == tokIdent && typeKeywords[t.text] && s.inDeclarationContext():
			if name, ok := s.typeNameAfter(s.i); ok {
				s.pendingType = name
			}
		case t.is(tokPunct, ";"):
			if s.pendingNS != "" {
				s.fileNS = s.pendingNS
			}
			s.pendingNS, s.pendingType = "", ""
		case t.is(tokPunct, "{"):
			s.openFrame()
		case t.is(tokPunct, "}"):
			if len(s.frames) > 0 {
				s.frames = s.frames[:len(s.frames)-1]
			}
		case t.is(tokPunct, "[") && s.attributeCanStart(s.i):
			if err := s.attributeLists(); err != nil {
				return err
			}
			continue
		}
		s.i++
	}
	return nil
}

func (s *scanner) openFrame() {
	switch {
	case s.pendingNS != "":
		s.frames = append(s.frames, frame{frameNamespace, s.pendingNS})
	case s.pendingType != "":
		s.frames = append(s.frames, frame{frameType, s.pendingType})
	default:
		s.frames = append(s.frames, frame{kind: frameOther})
	}
	s.pendingNS, s.pendingType = "", ""
}

// readDottedName reads "A.B.C" starting at s.i and leaves s.i after it.
func (s *scanner) readDottedName() string {
	var parts []string
	for s.i < len(s.toks) {
		t := s.toks[s.i]
		if t.kind == tokIdent {
			parts = append(parts, t.text)
		} else if !t.is(tokPunct, ".") {
			break
		}
		s.i++
	}
	return strings.Join(parts, ".")
}

// typeNameAfter returns the declared type name after the keyword at index k
// ("class Foo", "record struct Foo"). It reports false for uses such as the
// generic constraint "where T : class".
func (s *scanner) typeNameAfter(k int) (string, bool) {
	j := k + 1
	if s.toks[k].text == "record" && j < len(s.toks) && (s.toks[j].is(tokIdent, "class") || s.toks[j].is(tokIdent, "struct")) {
		j++
	}
	if j < len(s.toks) && s.toks[j].kind == tokIdent && !typeKeywords[s.toks[j].text] {
		return s.toks[j].text, true
	}
	return "", false
}

// attributeLists parses one or more consecutive "[...]" lists starting at s.i,
// then attaches their Spec attributes to the member that follows.
func (s *scanner) attributeLists() error {
	var attrs []attribute
	for s.i < len(s.toks) && s.toks[s.i].is(tokPunct, "[") {
		end := s.matching(s.i)
		if end < 0 {
			return s.errorf(s.toks[s.i].line, "unterminated attribute list")
		}
		list := s.toks[s.i+1 : end]
		s.i = end + 1
		if len(list) >= 2 && list[0].kind == tokIdent && list[1].is(tokPunct, ":") {
			if list[0].text == "assembly" || list[0].text == "module" {
				continue // assembly-level attributes belong to no member
			}
			list = list[2:]
		}
		for _, part := range splitTopLevel(list) {
			if a, ok := parseAttribute(part); ok {
				attrs = append(attrs, a)
			}
		}
	}

	var specs []attribute
	for _, a := range attrs {
		if specAttributeNames[a.name] && len(a.args) > 0 && isLiteral(a.args[0], "Spec") {
			specs = append(specs, a)
		}
	}
	if len(specs) == 0 {
		return nil
	}

	method, line, ok := s.methodAfterAttributes()
	if !ok {
		return s.errorf(specs[0].line, "Spec attribute must be on a test method, not on a type, property or field")
	}
	test := core.Test{Name: s.qualify(method), Where: core.Location{Path: s.path, Line: line}}
	for _, a := range specs {
		if len(a.args) < 2 || !isStringLiteral(a.args[1]) {
			return s.errorf(a.line, "Spec attribute value must be a string literal")
		}
		raw := a.args[1][0].value
		link := core.Link{Raw: raw, Where: core.Location{Path: s.path, Line: a.line}}
		if linkValueRe.MatchString(raw) {
			link.Key = raw
		}
		test.Links = append(test.Links, link)
	}
	test.Links = dedupeLinks(test.Links)
	s.tests = append(s.tests, test)
	return nil
}

// methodAfterAttributes looks at the member declared after the attribute lists.
// It returns the method name and line when the member is a method.
func (s *scanner) methodAfterAttributes() (string, int, bool) {
	if len(s.frames) == 0 || s.frames[len(s.frames)-1].kind != frameType {
		return "", 0, false
	}
	for j := s.i; j < len(s.toks); j++ {
		t := s.toks[j]
		switch {
		case t.kind == tokIdent && (typeKeywords[t.text] || t.text == "enum" || t.text == "delegate"):
			return "", 0, false
		case t.kind == tokPunct && (t.text == "{" || t.text == ";" || t.text == "=" || t.text == "=>"):
			return "", 0, false
		case t.is(tokPunct, "("):
			k := j - 1
			if k >= 0 && s.toks[k].is(tokPunct, ">") { // generic method: Name<T>(
				depth := 0
				for ; k >= s.i; k-- {
					if s.toks[k].is(tokPunct, ">") {
						depth++
					} else if s.toks[k].is(tokPunct, "<") {
						depth--
						if depth == 0 {
							k--
							break
						}
					}
				}
			}
			if k >= s.i && s.toks[k].kind == tokIdent {
				return s.toks[k].text, s.toks[k].line, true
			}
			return "", 0, false
		}
	}
	return "", 0, false
}

// qualify builds Namespace.Outer+Inner.Method from the current frames.
func (s *scanner) qualify(method string) string {
	var ns, types []string
	if s.fileNS != "" {
		ns = append(ns, s.fileNS)
	}
	for _, f := range s.frames {
		switch f.kind {
		case frameNamespace:
			ns = append(ns, f.name)
		case frameType:
			types = append(types, f.name)
		}
	}
	name := strings.Join(types, "+") + "." + method
	if len(ns) > 0 {
		name = strings.Join(ns, ".") + "." + name
	}
	return name
}

// matching returns the index of the bracket that closes the one at open, or -1.
func (s *scanner) matching(open int) int {
	depth := 0
	for j := open; j < len(s.toks); j++ {
		if s.toks[j].kind != tokPunct {
			continue
		}
		switch s.toks[j].text {
		case "[", "(", "{":
			depth++
		case "]", ")", "}":
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// splitTopLevel splits tokens at commas that are not nested in brackets.
func splitTopLevel(toks []token) [][]token {
	var parts [][]token
	depth, start := 0, 0
	for j, t := range toks {
		if t.kind != tokPunct {
			continue
		}
		switch t.text {
		case "(", "[", "{", "<":
			depth++
		case ")", "]", "}", ">":
			depth--
		case ",":
			if depth == 0 {
				parts = append(parts, toks[start:j])
				start = j + 1
			}
		}
	}
	if start < len(toks) {
		parts = append(parts, toks[start:])
	}
	return parts
}

// parseAttribute reads Name(args) from the tokens of one attribute.
func parseAttribute(toks []token) (attribute, bool) {
	var a attribute
	j := 0
	for j < len(toks) {
		t := toks[j]
		if t.kind == tokIdent {
			a.name, a.line = t.text, t.line
		} else if !(t.is(tokPunct, ".") || t.is(tokPunct, "::")) {
			break
		}
		j++
	}
	if a.name == "" {
		return attribute{}, false
	}
	a.name = strings.TrimSuffix(a.name, "Attribute")
	if j < len(toks) && toks[j].is(tokPunct, "(") && toks[len(toks)-1].is(tokPunct, ")") {
		for _, arg := range splitTopLevel(toks[j+1 : len(toks)-1]) {
			// Named arguments: "name: value" or "Name = value".
			if len(arg) >= 2 && arg[0].kind == tokIdent && (arg[1].is(tokPunct, ":") || arg[1].is(tokPunct, "=")) {
				arg = arg[2:]
			}
			a.args = append(a.args, arg)
		}
	}
	return a, true
}

func isStringLiteral(arg []token) bool {
	return len(arg) == 1 && arg[0].kind == tokString && arg[0].literal
}

func isLiteral(arg []token, value string) bool {
	return isStringLiteral(arg) && arg[0].value == value
}

// dedupeLinks removes repeated values (keeping the first occurrence) and sorts by value.
func dedupeLinks(links []core.Link) []core.Link {
	seen := map[string]bool{}
	var out []core.Link
	for _, l := range links {
		if !seen[l.Raw] {
			seen[l.Raw] = true
			out = append(out, l)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Raw < out[j].Raw })
	return out
}
