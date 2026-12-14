package golang

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// funcTest is a test function of one file, before it gets its package's import path.
type funcTest struct {
	Func  string
	Links []core.Link
	Line  int
}

// scanFile parses one _test.go file and returns its tests that carry at least
// one "// Spec:" link (contract G1), in source order. Source that does not parse
// is an error naming path:line:col; a Spec line on anything that is not a test
// is an error naming path:line.
func scanFile(relPath, src string) ([]funcTest, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, relPath, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	testing := testingNames(f)

	misplaced := func(doc *ast.CommentGroup, what string) error {
		if links := specLines(fset, relPath, doc); len(links) > 0 {
			return fmt.Errorf("%s:%d: \"// Spec:\" is on %s, which is not a test function", relPath, links[0].Where.Line, what)
		}
		return nil
	}

	if err := misplaced(f.Doc, "the package clause"); err != nil {
		return nil, err
	}
	var tests []funcTest
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			links := specLines(fset, relPath, d.Doc)
			if len(links) == 0 {
				continue
			}
			if !isTest(d, testing) {
				return nil, fmt.Errorf("%s:%d: \"// Spec:\" is on %s, which is not a test function", relPath, links[0].Where.Line, d.Name.Name)
			}
			tests = append(tests, funcTest{Func: d.Name.Name, Links: core.DedupeLinks(links), Line: fset.Position(d.Pos()).Line})
		case *ast.GenDecl:
			if err := misplaced(d.Doc, genDeclName(d)); err != nil {
				return nil, err
			}
			for _, spec := range d.Specs {
				if err := misplaced(specDoc(spec), specName(spec)); err != nil {
					return nil, err
				}
			}
		}
	}
	return tests, nil
}

// specLines returns the links of a doc comment: one per "//" line whose text
// starts with "Spec:" (case-sensitive). Block comments are never links.
func specLines(fset *token.FileSet, relPath string, doc *ast.CommentGroup) []core.Link {
	if doc == nil {
		return nil
	}
	var links []core.Link
	for _, c := range doc.List {
		text, ok := strings.CutPrefix(c.Text, "//")
		if !ok {
			continue
		}
		value, ok := strings.CutPrefix(strings.TrimSpace(text), "Spec:")
		if !ok {
			continue
		}
		where := core.Location{Path: relPath, Line: fset.Position(c.Pos()).Line}
		links = append(links, core.ParseLink(strings.TrimSpace(value), where))
	}
	return links
}

// testingNames returns how the file refers to package "testing": its local
// names, and "." when it is dot-imported.
func testingNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err != nil || p != "testing" {
			continue
		}
		switch {
		case imp.Name == nil:
			names["testing"] = true
		case imp.Name.Name != "_":
			names[imp.Name.Name] = true
		}
	}
	return names
}

// isTest applies the go test rule (research R3): name Test or Test followed by
// a character that is not a lower-case letter, no receiver, no type parameters,
// one *testing.T parameter and no results.
func isTest(d *ast.FuncDecl, testing map[string]bool) bool {
	name := d.Name.Name
	rest, ok := strings.CutPrefix(name, "Test")
	if !ok {
		return false
	}
	if r, _ := utf8.DecodeRuneInString(rest); rest != "" && unicode.IsLower(r) {
		return false
	}
	t := d.Type
	if d.Recv != nil || (t.TypeParams != nil && len(t.TypeParams.List) > 0) || (t.Results != nil && len(t.Results.List) > 0) {
		return false
	}
	if t.Params == nil || len(t.Params.List) != 1 || len(t.Params.List[0].Names) > 1 {
		return false
	}
	star, ok := t.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch x := star.X.(type) {
	case *ast.SelectorExpr:
		pkg, ok := x.X.(*ast.Ident)
		return ok && x.Sel.Name == "T" && testing[pkg.Name]
	case *ast.Ident:
		return x.Name == "T" && testing["."]
	}
	return false
}

func genDeclName(d *ast.GenDecl) string {
	if len(d.Specs) == 1 {
		return specName(d.Specs[0])
	}
	return "a " + d.Tok.String() + " declaration"
}

func specName(s ast.Spec) string {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return s.Name.Name
	case *ast.ValueSpec:
		return s.Names[0].Name
	case *ast.ImportSpec:
		return "an import"
	}
	return "a declaration"
}

func specDoc(s ast.Spec) *ast.CommentGroup {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return s.Doc
	case *ast.ValueSpec:
		return s.Doc
	case *ast.ImportSpec:
		return s.Doc
	}
	return nil
}
