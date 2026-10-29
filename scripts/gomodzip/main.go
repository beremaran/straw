// Command gomodzip writes the module zip that the Go toolchain and Forgejo's Go
// registry expect for the module in dir.
package main

import (
	"fmt"
	"os"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: gomodzip <module-dir> <version> <out.zip>")
		os.Exit(2)
	}
	dir, version, out := os.Args[1], os.Args[2], os.Args[3]
	if err := run(dir, version, out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir, version, out string) error {
	data, err := os.ReadFile(dir + "/go.mod")
	if err != nil {
		return err
	}
	path := modfile.ModulePath(data)
	if path == "" {
		return fmt.Errorf("%s/go.mod has no module line", dir)
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	return zip.CreateFromDir(f, module.Version{Path: path, Version: version}, dir)
}
