package main

import (
	"os"

	"github.com/gabejones11/go-cloud-backup-cli/internal/cli"
	"github.com/gabejones11/go-cloud-backup-cli/internal/logger"
)

func main() {
	if err := cli.Execute(); err != nil {
		logger.Error("Error: %v\n", err)
		os.Exit(1)
	}
}
