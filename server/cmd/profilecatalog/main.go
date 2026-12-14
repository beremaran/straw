package main

import (
	"flag"
	"fmt"
	"os"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog/catalog"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "extract":
		fs := flag.NewFlagSet("extract", flag.ExitOnError)
		dataDir := fs.String("data", "", "output directory for JSON data files")
		_ = fs.Parse(os.Args[2:])
		if *dataDir == "" {
			fatalf("extract requires -data <dir>")
		}
		families, err := catalog.ExtractCatalogue()
		if err != nil {
			fatalf("extract: %v", err)
		}
		if err := catalog.WriteFamilies(*dataDir, families); err != nil {
			fatalf("extract: %v", err)
		}
	case "generate":
		fs := flag.NewFlagSet("generate", flag.ExitOnError)
		dataDir := fs.String("data", "", "directory containing JSON data files")
		outDir := fs.String("out", "", "output directory for generated Go files")
		_ = fs.Parse(os.Args[2:])
		if *dataDir == "" || *outDir == "" {
			fatalf("generate requires -data <dir> -out <dir>")
		}
		if err := catalog.Generate(*dataDir, *outDir); err != nil {
			fatalf("generate: %v", err)
		}
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  profilecatalog extract -data <dir>
  profilecatalog generate -data <dir> -out <dir>`)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
