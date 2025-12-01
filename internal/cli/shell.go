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

		// Create a fresh command tree for every execution to ensure statelessness.
		rootCmd := NewRootCmd()
		args := strings.Fields(s)

		// Set the arguments for the root command.
		rootCmd.SetArgs(args)

		// Let cobra's Execute method handle finding the subcommand,
		// parsing flags (with interspersed mode now enabled),
		// validating arguments, and running the command.
		// Cobra's own error handling will print the correct messages for
		// unknown commands or incorrect arguments.
		if err := rootCmd.Execute(); err != nil {
			// Cobra handles printing the error, so we don't need to do anything here.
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
