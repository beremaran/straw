// Command straw provides the Straw CLI.
package main

import (
	"context"
	"os"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
