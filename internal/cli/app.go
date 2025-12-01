package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/gabejones11/go-cloud-backup-cli/internal/backup"
)

var version = "1.0.0"

// rootCmd is the base command for the CLI.
var rootCmd = &cobra.Command{
	Use:   "go-backup",
	Short: "Back up local directories to Google Drive",
	Long:  "go-backup is a CLI tool to scan local directories and back them up to Google Drive.",
	// This function is executed when `go-backup` is called without any subcommands.
	// It's the entry point for the interactive shell.
	Run: func(cmd *cobra.Command, args []string) {
		PrintBanner()
		cmd.Help()
		fmt.Println("\nEntering interactive shell. Type 'exit' to leave.")
		RunShell(cmd)
	},
}

// Execute is called from main() to run the root Cobra command.
// It determines whether to run in direct execution mode or interactive mode.
func Execute() error {
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = false
	rootCmd.AddCommand(newBackupCmd())
	rootCmd.AddCommand(newVersionCmd())

	// Cobra's Execute function will automatically handle the logic:
	// - If args are passed (e.g., `go-backup version`), it will run the subcommand.
	// - If no args are passed, it will run the rootCmd's `Run` function.
	return rootCmd.Execute()
}

func newBackupCmd() *cobra.Command {
	var cfg backup.Config
	var concurrency int

	cmd := &cobra.Command{
		Use:   "backup [source-directory]",
		Short: "Scan and back up a directory to Google Drive",
		Long:  "Scans a local directory and uploads its contents to a folder in Google Drive, preserving the directory structure.",
		Example: `  # Perform a backup of the '~/Documents/work' folder with the backup name 'WorkBackup'
  go-backup backup ~/Documents/work -n "WorkBackup"

  # Perform a dry run of a backup for the 'photos' directory
  go-backup backup /path/to/photos --dry-run

  # Back up the current directory with 8 concurrent upload workers
  go-backup backup . --concurrency 8`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg.SourceDir = args[0]

			if concurrency <= 0 {
				concurrency = runtime.NumCPU()
			}
			cfg.Concurrency = concurrency

			fmt.Printf("Source directory: %s\n", cfg.SourceDir)
			fmt.Printf("Backup name     : %s\n", cfg.BackupName)
			fmt.Printf("Mode            : %s\n", modeString(cfg.DryRun))
			fmt.Printf("Ignore hidden   : %v\n", cfg.IgnoreHidden)
			fmt.Printf("Concurrency     : %d workers\n\n", cfg.Concurrency)

			return backup.RunBackup(cfg)
		},
	}

	defaultWorkers := runtime.NumCPU()

	cmd.Flags().StringVarP(&cfg.BackupName, "name", "n", "default-backup", "Logical name for this backup job")
	cmd.Flags().BoolVar(&cfg.DryRun, "dry-run", false, "Scan and show what would be backed up, but do not upload anything")
	cmd.Flags().BoolVar(&cfg.IgnoreHidden, "ignore-hidden", true, "Ignore hidden files and folders (starting with a dot)")
	cmd.Flags().IntVar(&concurrency, "concurrency", defaultWorkers, fmt.Sprintf("Number of concurrent uploads (default %d)", defaultWorkers))

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print go-backup version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("go-backup version %s\n", version)
		},
	}
}

func modeString(dry bool) string {
	if dry {
		return "DRY RUN"
	}
	return "REAL RUN"
}
