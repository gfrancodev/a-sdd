// Command asdd is the deterministic runtime of the A-SDD plugin.
package main

import (
	"os"

	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
