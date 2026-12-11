package quote

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestDocComments checks the doc comments in exercise.go against our rules.
// It only runs when you ask for it:
//
//	CHECK_DOCS=1 go test ./part-3-doc-comments/ -run TestDocComments -v
func TestDocComments(t *testing.T) {
	if os.Getenv("CHECK_DOCS") == "" {
		t.Skip("run with CHECK_DOCS=1 to check the doc comments in exercise.go")
	}

	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "exercise.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse exercise.go: %v", err)
	}

	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			paramCount := 0
			for _, field := range declaration.Type.Params.List {
				paramCount += max(len(field.Names), 1)
			}
			hasResults := declaration.Type.Results != nil
			checkDoc(t, declaration.Name.Name, declaration.Doc, paramCount, hasResults)
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				doc := declaration.Doc
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					if spec.Doc != nil {
						doc = spec.Doc
					}
					checkDoc(t, spec.Name.Name, doc, 0, false)
				case *ast.ValueSpec:
					if spec.Doc != nil {
						doc = spec.Doc
					}
					for _, name := range spec.Names {
						checkDoc(t, name.Name, doc, 0, false)
					}
				}
			}
		}
	}
}

func checkDoc(t *testing.T, name string, doc *ast.CommentGroup, paramCount int, hasResults bool) {
	t.Helper()

	if doc == nil {
		t.Errorf("%s: has no doc comment", name)
		return
	}

	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "/*") {
			t.Errorf("%s: use // comments, not /* */", name)
			return
		}
	}

	text := doc.Text()
	if !strings.HasPrefix(text, name+" ") {
		t.Errorf("%s: the doc comment should start with %q", name, name+" ")
	}

	isExported := ast.IsExported(name)
	if isExported && paramCount >= 3 {
		if !strings.Contains(text, "Parameters:") {
			t.Errorf("%s: has %d parameters, so it needs a Parameters: list", name, paramCount)
		}
		if hasResults && !strings.Contains(text, "\nReturns ") {
			t.Errorf("%s: needs a line starting \"Returns \"", name)
		}
	}
}
