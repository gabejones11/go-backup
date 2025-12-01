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
		prompt.OptionPrefix("> "),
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
		cmd, _, err := rootCmd.Find(args)
		if err != nil || cmd == nil {
			fmt.Printf("Unknown command: %s\n", args[0])
			return
		}

		// Find the command the user wants to execute
		cmd, subArgs, err := rootCmd.Find(args)
		if err != nil {
			// This is a fallback for cobra's own error handling
			// It's triggered when a command is not found.
			fmt.Printf("Unknown command: %s\n", args[0])
			return
		}

		// Set the arguments for the found command
		cmd.SetArgs(subArgs)

		// Execute the found command
		if err := cmd.Execute(); err != nil {
			fmt.Fprintln(os.Stderr, err)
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
