package golang

import (
	"fmt"
	"path"
	"strconv"
	"strings"
)

// Module is one Go module of the audited repository (data-model.md → Module).
type Module struct {
	File string // repository-relative path of the go.mod file
	Path string // value of the module directive
	Dir  string // directory of File ("." for the repository root)
}

// parseModule reads the module directive of a go.mod file. Only that line
// matters to Aprumo: go.work files and replace directives are ignored.
func parseModule(file, content string) (Module, error) {
	for _, line := range strings.Split(content, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "module")
		if !ok || rest == "" || (rest[0] != ' ' && rest[0] != '\t' && rest[0] != '"' && rest[0] != '`') {
			continue
		}
		p := strings.TrimSpace(rest)
		if strings.HasPrefix(p, `"`) || strings.HasPrefix(p, "`") {
			unquoted, err := strconv.Unquote(p)
			if err != nil {
				return Module{}, fmt.Errorf("%s: invalid module path %s", file, p)
			}
			p = unquoted
		}
		if p == "" || strings.ContainsAny(p, " \t") {
			return Module{}, fmt.Errorf("%s: invalid module path %q", file, p)
		}
		return Module{File: file, Path: p, Dir: path.Dir(file)}, nil
	}
	return Module{}, fmt.Errorf("%s: no module directive", file)
}

// importPath returns the import path of the package in dir, a directory of the module.
func (m Module) importPath(dir string) string {
	if dir == m.Dir {
		return m.Path
	}
	rel := dir
	if m.Dir != "." {
		rel = strings.TrimPrefix(dir, m.Dir+"/")
	}
	return m.Path + "/" + rel
}
