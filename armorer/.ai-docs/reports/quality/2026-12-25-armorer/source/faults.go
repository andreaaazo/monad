// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command faults lists every small fault it can seed in the Go code of a module, one JSON object
// for each: the file, the line, the operator, and the bytes to put in place of others.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type fault struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Operator string `json:"operator"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Old      string `json:"old"`
	New      string `json:"new"`
}

var swaps = map[token.Token]string{
	token.LSS: "<=", token.LEQ: "<", token.GTR: ">=", token.GEQ: ">",
	token.EQL: "!=", token.NEQ: "==", token.LAND: "||", token.LOR: "&&",
	token.ADD: "-", token.SUB: "+", token.MUL: "/", token.QUO: "*",
}

func main() {
	root := os.Args[1]
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != root && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		set := token.NewFileSet()
		tree, err := parser.ParseFile(set, path, content, 0)
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(root, path)
		add := func(operator string, from, to token.Pos, text string) {
			start, end := set.Position(from).Offset, set.Position(to).Offset
			_ = out.Encode(fault{name, set.Position(from).Line, operator, start, end, string(content[start:end]), text})
		}
		ast.Inspect(tree, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.IfStmt:
				old := string(content[set.Position(node.Cond.Pos()).Offset:set.Position(node.Cond.End()).Offset])
				add("condition inverted", node.Cond.Pos(), node.Cond.End(), "!("+old+")")
			case *ast.BinaryExpr:
				if swap, found := swaps[node.Op]; found {
					operator := "comparison moved"
					switch node.Op {
					case token.LAND, token.LOR:
						operator = "and/or swapped"
					case token.ADD, token.SUB, token.MUL, token.QUO:
						operator = "arithmetic swapped"
					}
					add(operator, node.OpPos, node.OpPos+token.Pos(len(node.Op.String())), swap)
				}
			case *ast.ReturnStmt:
				if len(node.Results) > 0 {
					last := node.Results[len(node.Results)-1]
					_, isCall := last.(*ast.CallExpr)
					ident, isIdent := last.(*ast.Ident)
					_, isUnary := last.(*ast.UnaryExpr)
					if isCall || isUnary || isIdent && ident.Name != "nil" && ident.Name != "true" && ident.Name != "false" {
						add("refusal swallowed", last.Pos(), last.End(), "nil")
					}
				}
			case *ast.BasicLit:
				switch node.Kind {
				case token.INT:
					number, err := strconv.Atoi(node.Value)
					if err == nil {
						add("number changed", node.Pos(), node.End(), strconv.Itoa(number+1))
					}
				case token.FLOAT:
					number, err := strconv.ParseFloat(node.Value, 64)
					if err == nil {
						add("number changed", node.Pos(), node.End(), fmt.Sprint(number*1.01))
					}
				}
			case *ast.ExprStmt:
				if _, isCall := node.X.(*ast.CallExpr); isCall {
					add("statement left out", node.Pos(), node.End(), "")
				}
			case *ast.BranchStmt:
				if node.Tok == token.CONTINUE {
					add("statement left out", node.Pos(), node.End(), "")
				}
			case *ast.CompositeLit:
				if _, isList := node.Type.(*ast.ArrayType); isList && len(node.Elts) > 1 {
					for index, element := range node.Elts {
						if index+1 < len(node.Elts) {
							add("element left out", element.Pos(), node.Elts[index+1].Pos(), "")
						} else {
							add("element left out", element.Pos(), element.End(), "")
						}
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		panic(err)
	}
}
