package cli

import (
	"fmt"
	"runtime"

	"github.com/gabejones11/go-cloud-backup-cli/internal/backup"
	"github.com/gabejones11/go-cloud-backup-cli/internal/logger"
	"github.com/spf13/cobra"
)

var version = "1.0.0"

// NewRootCmd creates a new root command for the application.
// This is used to create a fresh command tree for both direct execution
// and for each command run in the interactive shell.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "go-backup",
		Short: "Back up local directories to Google Drive",
		Long: `go-backup is a CLI tool to scan local directories and back them up to Google Drive.

Common Command Examples:
  # Perform a backup of the '~/Documents/work' folder with the backup name 'WorkBackup'
  go-backup backup ~/Documents/work -n "WorkBackup"

  # Perform a dry run of a backup for the 'photos' directory
  go-backup backup /path/to/photos --dry-run
`,
		// This function is executed when `go-backup` is called without any subcommands.
		// It's the entry point for the interactive shell.
		Run: func(cmd *cobra.Command, args []string) {
			PrintBanner()
			cmd.Help()
			logger.Infoln("\nEntering interactive shell. Type 'exit' to leave.")
			RunShell()
		},
	}

	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = false
	rootCmd.AddCommand(newBackupCmd())
	rootCmd.AddCommand(newVersionCmd())

	return rootCmd
}

// Execute is called from main() to run the root Cobra command in direct execution mode.
func Execute() error {
	cmd := NewRootCmd()
	return cmd.Execute()
}

func newBackupCmd() *cobra.Command {
	var cfg backup.Config
	var concurrency int

	cmd := &cobra.Command{
		Use:   "backup [source-directory]",
		Short: "Scan and back up a directory to Google Drive",
		Long:  "Scans a local directory and uploads its contents to a folder in Google Drive, preserving the directory structure.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg.SourceDir = args[0]

			if concurrency <= 0 {
				concurrency = runtime.NumCPU()
			}
			cfg.Concurrency = concurrency

			logger.Infoln("Source directory: %s", cfg.SourceDir)
			logger.Infoln("Backup name     : %s", cfg.BackupName)
			if cfg.DryRun {
				logger.Warning("Mode            : %s", modeString(cfg.DryRun))
			} else {
				logger.Infoln("Mode            : %s", modeString(cfg.DryRun))
			}
			logger.Infoln("Ignore hidden   : %v", cfg.IgnoreHidden)
			logger.Infoln("Concurrency     : %d workers\n", cfg.Concurrency)

			return backup.RunBackup(cfg)
		},
	}

	defaultWorkers := runtime.NumCPU()

	cmd.Flags().StringVarP(&cfg.BackupName, "name", "n", "default-backup", "Logical name for this backup job")
	cmd.Flags().BoolVar(&cfg.DryRun, "dry-run", false, "Scan and show what would be backed up, but do not upload anything")
	cmd.Flags().BoolVar(&cfg.IgnoreHidden, "ignore-hidden", true, "Ignore hidden files and folders (starting with a dot)")
	cmd.Flags().IntVar(&concurrency, "concurrency", defaultWorkers, fmt.Sprintf("Number of concurrent uploads (default %d)", defaultWorkers))

	// Allow flags to be interspersed with positional arguments
	cmd.Flags().SetInterspersed(true)

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print go-backup version",
		Run: func(cmd *cobra.Command, args []string) {
			logger.Infoln("go-backup version %s", version)
		},
	}
}

func modeString(dry bool) string {
	if dry {
		return "DRY RUN"
	}
	return "REAL RUN"
}
