package main

import (
	"os"

	"github.com/song-gyumin/code-grok/docgen/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
