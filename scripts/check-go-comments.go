package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: check-go-comments <manifest-file>")
		os.Exit(2)
	}
	manifest, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	failed := false
	for _, path := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		if path == "" {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		generated := false
		for _, g := range f.Comments {
			for _, c := range g.List {
				if strings.Contains(c.Text, "Code generated") || strings.Contains(c.Text, "DO NOT EDIT") || strings.Contains(c.Text, "@protoc_insertion_point") {
					generated = true
				}
			}
		}
		if generated {
			continue
		}
		for _, g := range f.Comments {
			for _, c := range g.List {
				if strings.HasPrefix(c.Text, "//go:") {
					continue
				}
				pos := fset.Position(c.Pos())
				first := strings.SplitN(strings.TrimSpace(c.Text), "\n", 2)[0]
				fmt.Printf("%s:%d: comment not allowed: %s\n", path, pos.Line, first)
				failed = true
			}
		}
	}
	if failed {
		os.Exit(1)
	}
}
