package main

import (
	"os"

	"github.com/selimstone/procmosaic/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
