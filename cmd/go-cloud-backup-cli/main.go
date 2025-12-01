package main

import (
	"fmt"
	"os"

	"github.com/gabejones11/go-cloud-backup-cli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
