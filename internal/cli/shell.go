package cli

import (
	"fmt"
	"os"
	"strings"

	prompt "github.com/c-bata/go-prompt"
)

// RunShell starts the interactive shell.
func RunShell() {
	p := prompt.New(
		executor(),
		completer(),
		prompt.OptionTitle("go-backup-cli"),
		prompt.OptionPrefix("go-backup > "),
		prompt.OptionPrefixTextColor(prompt.Yellow),
	)
	p.Run()
}

func executor() func(s string) {
	return func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if s == "exit" || s == "quit" {
			fmt.Println("Bye!")
			os.Exit(0)
		}

		// Create a fresh command tree for every execution to ensure statelessness
		rootCmd := NewRootCmd()
		args := strings.Fields(s)

		// Find the command and its arguments
		cmd, subArgs, err := rootCmd.Find(args)
		if err != nil || cmd == nil {
			rootCmd.SetArgs(args)
			if err := rootCmd.Execute(); err != nil {
				// This will catch cobra's "unknown command" error and print it.
			}
			return
		}

		// If the user just types the root command (e.g., "go-backup"), show help.
		if cmd == rootCmd {
			cmd.Help()
			return
		}

		// Manually run argument validation before executing.
		// This prevents cobra's default error handling from re-executing the root command.
		if err := cmd.ValidateArgs(subArgs); err != nil {
			fmt.Fprintln(os.Stderr, err)
			fmt.Fprintln(os.Stderr, "")
			cmd.Help()
			return
		}

		// For any other valid command, set its args and execute it.
		cmd.SetArgs(subArgs)
		if err := cmd.Execute(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func completer() func(d prompt.Document) []prompt.Suggest {
	// This is a basic completer. A more advanced version could dynamically
	// get suggestions from the cobra command tree.
	return func(d prompt.Document) []prompt.Suggest {
		s := []prompt.Suggest{
			{Text: "backup", Description: "Scan and back up a directory to Google Drive"},
			{Text: "version", Description: "Print go-backup version"},
			{Text: "help", Description: "Help about any command"},
			{Text: "exit", Description: "Exit the interactive shell"},
		}
		return prompt.FilterHasPrefix(s, d.GetWordBeforeCursor(), true)
	}
}