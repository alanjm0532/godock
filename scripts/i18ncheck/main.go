package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const localesImport = "github.com/alanjm0532/godock/locales"

type catalog struct {
	Keys      map[string]string
	Used      map[string]bool
	Accessors map[string]string
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fail(err)
	}

	catalog, catalogErr := loadCatalog(root)
	if catalogErr != nil {
		fail(catalogErr)
	}
	if scanErr := scanGoFiles(root, catalog); scanErr != nil {
		fail(scanErr)
	}

	var unused []string
	for key := range catalog.Keys {
		if !catalog.Used[key] {
			unused = append(unused, key)
		}
	}
	sort.Strings(unused)
	for _, key := range unused {
		fmt.Printf("locales/en.json: unused message %q\n", key)
	}
	if len(unused) > 0 {
		os.Exit(1)
	}
}

func loadCatalog(root string) (*catalog, error) {
	// #nosec G304 -- this checker intentionally reads files from the selected project root.
	data, readErr := os.ReadFile(filepath.Join(root, "locales", "en.json"))
	if readErr != nil {
		return nil, readErr
	}
	var messages map[string]json.RawMessage
	if unmarshalErr := json.Unmarshal(data, &messages); unmarshalErr != nil {
		return nil, unmarshalErr
	}

	result := &catalog{
		Keys:      make(map[string]string),
		Used:      make(map[string]bool),
		Accessors: make(map[string]string),
	}
	for key := range messages {
		if strings.HasPrefix(key, "@") {
			continue
		}
		result.Keys[key] = key
	}

	file, parseErr := parser.ParseFile(token.NewFileSet(), filepath.Join(root, "locales", "catalog_gen.go"), nil, 0)
	if parseErr != nil {
		return nil, parseErr
	}
	for _, declaration := range file.Decls {
		function, isFunction := declaration.(*ast.FuncDecl)
		if !isFunction || function.Body == nil {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			literal, isLiteral := node.(*ast.BasicLit)
			if !isLiteral || literal.Kind != token.STRING {
				return true
			}
			key, unquoteErr := strconv.Unquote(literal.Value)
			if unquoteErr == nil && result.Keys[key] != "" {
				result.Accessors[key] = function.Name.Name
			}
			return true
		})
	}
	return result, nil
}

func scanGoFiles(root string, catalog *catalog) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == ".git" || info.Name() == "build" || info.Name() == "locales" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || filepath.Base(path) == "catalog_gen.go" {
			return nil
		}

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		aliases := localeAliases(file)
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok || !aliases[packageAlias(selector.X)] {
				return true
			}
			for key, accessor := range catalog.Accessors {
				if accessor == selector.Sel.Name {
					catalog.Used[key] = true
				}
			}
			return true
		})
		return nil
	})
}

func localeAliases(file *ast.File) map[string]bool {
	aliases := make(map[string]bool)
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != localesImport {
			continue
		}
		if spec.Name != nil {
			aliases[spec.Name.Name] = true
		} else {
			aliases["locales"] = true
		}
	}
	return aliases
}

func packageAlias(expression ast.Expr) string {
	switch expression := expression.(type) {
	case *ast.Ident:
		return expression.Name
	case *ast.SelectorExpr:
		return packageAlias(expression.X)
	case *ast.CallExpr:
		return packageAlias(expression.Fun)
	case *ast.IndexExpr:
		return packageAlias(expression.X)
	case *ast.IndexListExpr:
		return packageAlias(expression.X)
	default:
		return ""
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
