package main

import (
	"os"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
