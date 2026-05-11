package main

import (
	"os"

	"github.com/biva8710/my-go-bin/cmd/sshm/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
