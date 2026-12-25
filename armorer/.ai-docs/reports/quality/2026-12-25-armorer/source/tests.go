// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command tests lists every test of a module, one JSON object for each: where it is, how long its
// text is, and what it reaches, through the functions of its package: memory alone, the disk,
// another program, or the browser.
package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type function struct {
	calls map[string]bool
	file  string
	line  int
	lines int
}

type row struct {
	Package string `json:"package"`
	Test    string `json:"test"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Lines   int    `json:"lines"`
	Reaches string `json:"reaches"`
}

// The outside of the process, by the names the code of the module uses.
var outside = map[string]string{
	"os.ReadFile": "disk", "os.DirFS": "disk", "os.WriteFile": "disk", "os.MkdirAll": "disk",
	"os.Stat": "disk", "os.Symlink": "disk", "os.OpenRoot": "disk", "os.Open": "disk",
	"t.TempDir": "disk", "dtcg.Load": "disk", "dtcg.Declared": "disk",
	"exec.Command": "program", "exec.CommandContext": "program",
}

func main() {
	root := os.Args[1]
	packages := make(map[string]map[string][]function)
	set := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != root && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		tree, err := parser.ParseFile(set, path, nil, 0)
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(root, path)
		folder := filepath.Dir(name)
		if packages[folder] == nil {
			packages[folder] = make(map[string][]function)
		}
		for _, declared := range tree.Decls {
			body, isFunction := declared.(*ast.FuncDecl)
			if !isFunction || body.Body == nil {
				continue
			}
			calls := make(map[string]bool)
			ast.Inspect(body.Body, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.SelectorExpr:
					if owner, isName := node.X.(*ast.Ident); isName {
						calls[owner.Name+"."+node.Sel.Name] = true
					}
					calls["."+node.Sel.Name] = true
				case *ast.Ident:
					calls[node.Name] = true
				}
				return true
			})
			start, end := set.Position(body.Pos()).Line, set.Position(body.End()).Line
			key := body.Name.Name
			if body.Recv != nil {
				key = "." + key
			}
			packages[folder][key] = append(packages[folder][key], function{calls, name, start, end - start + 1})
		}
		return nil
	})
	if err != nil {
		panic(err)
	}

	out := json.NewEncoder(os.Stdout)
	for folder, functions := range packages {
		for name, declared := range functions {
			test := declared[0]
			if !strings.HasPrefix(name, "Test") || !strings.HasSuffix(test.file, "_test.go") {
				continue
			}
			reached, seen, pending := map[string]bool{}, map[string]bool{name: true}, []string{name}
			for len(pending) > 0 {
				for _, inner := range functions[pending[0]] {
					for call := range inner.calls {
						if kind, found := outside[call]; found {
							reached[kind] = true
						}
						if _, found := functions[call]; found && !seen[call] {
							seen[call] = true
							pending = append(pending, call)
						}
					}
				}
				pending = pending[1:]
			}
			kind := "memory"
			switch {
			case seen["browse"]:
				kind = "browser"
			case reached["program"]:
				kind = "program"
			case reached["disk"]:
				kind = "disk"
			}
			_ = out.Encode(row{folder, name, test.file, test.line, test.lines, kind})
		}
	}
}
