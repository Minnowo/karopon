// Checks the API source: every Problem and FieldProblem literal sets a Code, so no error reaches
// a client without one, and the params sent with each code are the ones its message in
// src/ui/src/i18n/en.ts uses (see error_codes.go).

package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryProblemLiteralHasACode(t *testing.T) {

	checked := 0

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}

		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || !isProblemType(lit.Type) {
				return true
			}
			checked++
			assert.True(t, hasCodeField(lit), "%s: problem literal without Code", fset.Position(lit.Pos()))

			return true
		})

		return nil
	})
	require.NoError(t, err)
	assert.Positive(t, checked, "no problem literals found; is the test looking in the right place?")
}

// enParamMessage matches a message in en.ts that takes params: `  api_err_x: (p: {a: number; b: string}) =>`.
var enParamMessage = regexp.MustCompile(`(?m)^\s+(api_err_\w+): \(p: \{([^}]*)\}\)`)

func TestProblemParamsMatchTheirMessages(t *testing.T) {

	want := messageParams(t)
	sent := sentParams(t)

	for code, keys := range sent {
		assert.Equal(t, want[code], keys, "params of %s: server sends %v, en.ts expects %v", code, keys, want[code])
	}
	for code, keys := range want {
		_, ok := sent[code]
		assert.True(t, ok, "%s takes params %v in en.ts but the server never sends them", code, keys)
	}
}

// messageParams returns, by code, the sorted param names each en.ts message takes.
func messageParams(t *testing.T) map[string][]string {

	t.Helper()

	en, err := os.ReadFile("../ui/src/i18n/en.ts")
	require.NoError(t, err)

	want := map[string][]string{}

	for _, m := range enParamMessage.FindAllStringSubmatch(string(en), -1) {
		var keys []string
		for field := range strings.SplitSeq(m[2], ";") {
			name, _, _ := strings.Cut(strings.TrimSpace(field), ":")
			if name != "" {
				keys = append(keys, strings.TrimSpace(name))
			}
		}
		slices.Sort(keys)
		want[m[1]] = keys
	}

	require.NotEmpty(t, want, "no messages with params found in en.ts")

	return want
}

// sentParams returns, by code, the sorted param names the server sends with it: each api.Params
// literal next to an api.Code constant, in a struct literal (Code: ..., Params: ...) or in the same
// call's arguments.
func sentParams(t *testing.T) map[string][]string {

	t.Helper()

	values := codeValues(t)
	sent := map[string][]string{}

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}

		ast.Inspect(file, func(n ast.Node) bool {
			code, keys, ok := codeAndParams(n, values)
			if !ok {
				return true
			}
			if prev, seen := sent[code]; seen {
				assert.Equal(t, prev, keys, "%s: %s sent with different params", fset.Position(n.Pos()), code)
			}
			sent[code] = keys

			return true
		})

		return nil
	})
	require.NoError(t, err)

	return sent
}

// codeAndParams returns the code and param names when n is a struct literal or call that holds
// both an ErrorCode constant and a Params literal.
func codeAndParams(n ast.Node, values map[string]string) (string, []string, bool) {

	var exprs []ast.Expr

	switch x := n.(type) {
	case *ast.CompositeLit:
		for _, elt := range x.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				exprs = append(exprs, kv.Value)
			}
		}
	case *ast.CallExpr:
		exprs = x.Args
	default:
		return "", nil, false
	}

	code, keys, found := "", []string(nil), false

	for _, e := range exprs {
		if c, ok := codeOf(e, values); ok {
			code = c
		}
		if k, ok := paramKeys(e); ok {
			keys, found = k, true
		}
	}

	return code, keys, code != "" && found
}

// codeValues maps each ErrorCode constant name in error_codes.go to its value.
func codeValues(t *testing.T) map[string]string {

	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "error_codes.go", nil, 0)
	require.NoError(t, err)

	out := map[string]string{}

	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || len(spec.Values) != 1 {
			return true
		}
		lit, ok := spec.Values[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		value, err := strconv.Unquote(lit.Value)
		require.NoError(t, err)
		out[spec.Names[0].Name] = value

		return true
	})

	return out
}

// codeOf returns the code value when e is an ErrorCode constant, bare or as api.X.
func codeOf(e ast.Expr, values map[string]string) (string, bool) {

	name := ""

	switch x := e.(type) {
	case *ast.Ident:
		name = x.Name
	case *ast.SelectorExpr:
		name = x.Sel.Name
	}

	value, ok := values[name]

	return value, ok
}

// paramKeys returns the sorted keys when e is a Params literal, bare or as api.Params.
func paramKeys(e ast.Expr) ([]string, bool) {

	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}

	name := ""

	switch x := lit.Type.(type) {
	case *ast.Ident:
		name = x.Name
	case *ast.SelectorExpr:
		name = x.Sel.Name
	}

	if name != "Params" {
		return nil, false
	}

	keys := []string{}

	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.BasicLit); ok && key.Kind == token.STRING {
			k, err := strconv.Unquote(key.Value)
			if err == nil {
				keys = append(keys, k)
			}
		}
	}

	slices.Sort(keys)

	return keys, true
}

// isProblemType reports whether expr names Problem or FieldProblem, bare or as api.X.
func isProblemType(expr ast.Expr) bool {

	name := ""

	switch e := expr.(type) {
	case *ast.Ident:
		name = e.Name
	case *ast.SelectorExpr:
		name = e.Sel.Name
	}

	return name == "Problem" || name == "FieldProblem"
}

func hasCodeField(lit *ast.CompositeLit) bool {

	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Code" {
			return true
		}
	}

	return false
}
