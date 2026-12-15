package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const directive = "//go:"

func isDirective(c *ast.Comment) bool {
	return strings.HasPrefix(c.Text, directive)
}

func onlyDirectives(g *ast.CommentGroup) bool {
	if len(g.List) == 0 {
		return false
	}
	for _, c := range g.List {
		if !isDirective(c) {
			return false
		}
	}
	return true
}

func commentText(c *ast.Comment) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*"))
}

func groupText(g *ast.CommentGroup) string {
	var parts []string
	for _, c := range g.List {
		if t := commentText(c); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func fileFails(path string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("%s: parse: %v", path, err)}
	}
	var fails []string
	for _, g := range f.Comments {
		if onlyDirectives(g) {
			continue
		}
		fails = append(fails, fmt.Sprintf("%s:%d: %s", path, fset.Position(g.Pos()).Line, groupText(g)))
	}
	return fails
}

func goFiles(root string) []string {
	var files []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == "build" || info.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !info.IsDir() && strings.HasSuffix(p, ".go") {
			files = append(files, p)
		}
		return nil
	})
	slices.Sort(files)
	return files
}

func repoRoot(dir string) string {
	abs, err := filepath.Abs(dir)
	if err == nil {
		dir = abs
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func fail(roots []string) int {
	exit := 0
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "nocomment:", root, err)
			exit = 1
			continue
		}
		files := []string{root}
		if info.IsDir() {
			files = goFiles(root)
		}
		for _, p := range files {
			for _, f := range fileFails(p) {
				fmt.Fprintln(os.Stderr, f)
				exit = 1
			}
		}
	}
	return exit
}

func main() {
	roots := os.Args[1:]
	if len(roots) == 0 {
		roots = []string{repoRoot(".")}
	}
	os.Exit(fail(roots))
}
