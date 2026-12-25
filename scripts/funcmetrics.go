//go:build ignore

// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

// funcmetrics reports non-test Go functions exceeding function-length
// (>60 lines) or Halstead difficulty (>30) using only the Go standard
// library. Output format matches scripts/complexity-gate.sh:
//
//	<tool>\t<score>\t<package>\t<function>\t<file>
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"sort"
	"strings"
)

type finding struct {
	tool  string
	score int
	pkg   string
	fn    string
	file  string
}

func main() {
	maxLines := flag.Int("max-lines", 60, "maximum function line count")
	maxHalstead := flag.Int("max-halstead", 30, "maximum Halstead difficulty")
	flag.Parse()

	var out []finding
	for _, path := range flag.Args() {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "funcmetrics: parse %s: %v\n", path, err)
			os.Exit(2)
		}
		pkg := file.Name.Name
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			name := funcName(fd)
			lines := fset.Position(fd.Body.Rbrace).Line - fset.Position(fd.Pos()).Line + 1
			if lines > *maxLines {
				out = append(out, finding{tool: "lines", score: lines, pkg: pkg, fn: name, file: path})
			}
			hd := int(math.Round(halsteadDifficulty(fd.Body)))
			if hd > *maxHalstead {
				out = append(out, finding{tool: "halstead", score: hd, pkg: pkg, fn: name, file: path})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.tool != b.tool {
			return a.tool < b.tool
		}
		if a.pkg != b.pkg {
			return a.pkg < b.pkg
		}
		if a.fn != b.fn {
			return a.fn < b.fn
		}
		return a.file < b.file
	})
	for _, f := range out {
		fmt.Printf("%s\t%d\t%s\t%s\t%s\n", f.tool, f.score, f.pkg, f.fn, f.file)
	}
}

func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	return "(" + exprName(fd.Recv.List[0].Type) + ")." + fd.Name.Name
}

func exprName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return "*" + exprName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return exprName(t.X)
	default:
		return "T"
	}
}

func halsteadDifficulty(body *ast.BlockStmt) float64 {
	ops := map[string]int{}
	operands := map[string]int{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BinaryExpr:
			ops[x.Op.String()]++
		case *ast.UnaryExpr:
			ops["u:"+x.Op.String()]++
		case *ast.AssignStmt:
			ops[x.Tok.String()]++
		case *ast.IncDecStmt:
			ops[x.Tok.String()]++
		case *ast.CallExpr:
			ops["call"]++
		case *ast.IfStmt:
			ops["if"]++
		case *ast.ForStmt, *ast.RangeStmt:
			ops["for"]++
		case *ast.SwitchStmt, *ast.TypeSwitchStmt:
			ops["switch"]++
		case *ast.SelectStmt:
			ops["select"]++
		case *ast.ReturnStmt:
			ops["return"]++
		case *ast.DeferStmt:
			ops["defer"]++
		case *ast.GoStmt:
			ops["go"]++
		case *ast.Ident:
			if !strings.HasPrefix(x.Name, "_") {
				operands[x.Name]++
			}
		case *ast.BasicLit:
			operands[x.Kind.String()+":"+x.Value]++
		}
		return true
	})
	n1 := float64(len(ops))
	n2 := float64(len(operands))
	if n2 == 0 {
		return 0
	}
	var N2 float64
	for _, c := range operands {
		N2 += float64(c)
	}
	return (n1 / 2.0) * (N2 / n2)
}
