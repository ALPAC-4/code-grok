package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "docgen",
	Short: "Code documentation generator and indexer",
	Long: `docgen is a CLI tool that analyzes code repositories and generates
detailed documentation using Claude CLI, then indexes them into Qdrant for search.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(indexCmd)
}
