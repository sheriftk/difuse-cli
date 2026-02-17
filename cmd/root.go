package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/peterh/liner"
	"github.com/spf13/cobra"
)

var (
	historyFile = filepath.Join(os.TempDir(), ".difuse_history")
)

var rootCmd = &cobra.Command{
	Use:   "difuse-cli",
	Short: "Difuse CLI - Network and Telephony Management",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			runInteractiveShell(cmd)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runInteractiveShell(cmd *cobra.Command) {
	line := liner.NewLiner()
	defer line.Close()

	line.SetCtrlCAborts(true)

	// --- ADVANCED DEEP TAB COMPLETION ---
	line.SetCompleter(func(line string) (c []string) {
		parts := strings.Fields(line)

		// If the line ends with a space, we are looking for the next level
		isNewWord := strings.HasSuffix(line, " ")

		targetCmd := cmd
		searchPrefix := ""

		if len(parts) > 0 {
			// Traverse the command tree to find the deepest command typed so far
			foundCmd, _, _ := cmd.Find(parts)
			if foundCmd != nil {
				targetCmd = foundCmd
			}

			if !isNewWord {
				searchPrefix = parts[len(parts)-1]
			}
		}

		// Look at the children of the current command
		for _, child := range targetCmd.Commands() {
			if strings.HasPrefix(child.Name(), strings.ToLower(searchPrefix)) {
				// Reconstruct the full string for the suggestion
				suggestion := child.Name()
				if len(parts) > 0 {
					if isNewWord {
						suggestion = line + child.Name()
					} else {
						suggestion = strings.Join(parts[:len(parts)-1], " ") + " " + child.Name()
					}
				}
				c = append(c, strings.TrimSpace(suggestion))
			}
		}
		return
	})
	// ------------------------------------

	if f, err := os.Open(historyFile); err == nil {
		line.ReadHistory(f)
		f.Close()
	}

	fmt.Println("Difuse Interactive Shell")
	fmt.Println("Use Tab for completion, Up/Down for history")

	for {
		input, err := line.Prompt("difuse-cli> ")
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			break
		}

		line.AppendHistory(input)
		if f, err := os.Create(historyFile); err == nil {
			line.WriteHistory(f)
			f.Close()
		}

		inputArgs := strings.Fields(input)
		cmd.SetArgs(inputArgs)
		cmd.ExecuteContext(cmd.Context())
	}
}
