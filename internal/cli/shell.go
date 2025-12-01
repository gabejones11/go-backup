package cli

import (
	"fmt"
	"os"
	"strings"

	prompt "github.com/c-bata/go-prompt"
	"github.com/spf13/cobra"
)

// RunShell starts the interactive shell.
func RunShell(rootCmd *cobra.Command) {
	p := prompt.New(
		executor(rootCmd),
		completer(rootCmd),
		prompt.OptionTitle("go-backup-cli"),
		prompt.OptionPrefix("go-backup > "),
		prompt.OptionPrefixTextColor(prompt.Yellow),
	)
	p.Run()
}

func executor(rootCmd *cobra.Command) func(s string) {
	return func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if s == "exit" || s == "quit" {
			fmt.Println("Bye!")
			os.Exit(0)
		}

		args := strings.Fields(s)
		cmd, subArgs, err := rootCmd.Find(args)
		if err != nil || cmd == nil {
			fmt.Printf("Unknown command: %s\n", args[0])
			return
		}

		// Manually parse flags for the specific command
		if err := cmd.ParseFlags(subArgs); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		
		// Get the arguments that are not flags
		nonFlagArgs := cmd.Flags().Args()

		// Directly invoke the command's Run function
		// This bypasses cobra's lifecycle hooks which can cause issues in a shell.
		if cmd.RunE != nil {
			if err := cmd.RunE(cmd, nonFlagArgs); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		} else if cmd.Run != nil {
			cmd.Run(cmd, nonFlagArgs)
		}
	}
}

func completer(rootCmd *cobra.Command) func(d prompt.Document) []prompt.Suggest {
	return func(d prompt.Document) []prompt.Suggest {
		s := []prompt.Suggest{
			// Add your commands here
			{Text: "backup", Description: "Scan and back up a directory to Google Drive"},
			{Text: "version", Description: "Print go-backup version"},
			{Text: "exit", Description: "Exit the interactive shell"},
		}
		return prompt.FilterHasPrefix(s, d.GetWordBeforeCursor(), true)
	}
}
