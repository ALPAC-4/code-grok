package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/song-gyumin/code-grok/docgen/internal/analyzer"
	"github.com/song-gyumin/code-grok/docgen/internal/git"
	"github.com/spf13/cobra"
)

var (
	repoURL      string
	dirPath      string
	outputDir    string
	excludeDirs  []string
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate documentation from a repository",
	Long: `Generate detailed code documentation from a Git repository or local directory.
Uses Claude CLI to analyze code and generate structured documentation with line references.`,
	RunE: runGenerate,
}

func init() {
	generateCmd.Flags().StringVar(&repoURL, "repo", "", "Git repository URL to clone and analyze")
	generateCmd.Flags().StringVar(&dirPath, "dir", "", "Local directory path to analyze")
	generateCmd.Flags().StringVar(&outputDir, "output", "./docs", "Output directory for generated documentation")
	generateCmd.Flags().StringSliceVar(&excludeDirs, "exclude", []string{}, "Directories/patterns to exclude (e.g., --exclude test,build,*.spec.ts)")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	if repoURL == "" && dirPath == "" {
		return fmt.Errorf("either --repo or --dir must be specified")
	}

	if repoURL != "" && dirPath != "" {
		return fmt.Errorf("--repo and --dir are mutually exclusive")
	}

	var targetDir string
	var cleanup func()

	if repoURL != "" {
		fmt.Printf("Cloning repository: %s\n", repoURL)
		clonedDir, cleanupFn, err := git.Clone(repoURL)
		if err != nil {
			return fmt.Errorf("failed to clone repository: %w", err)
		}
		targetDir = clonedDir
		cleanup = cleanupFn
		defer cleanup()
	} else {
		absPath, err := filepath.Abs(dirPath)
		if err != nil {
			return fmt.Errorf("failed to resolve directory path: %w", err)
		}
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return fmt.Errorf("directory does not exist: %s", absPath)
		}
		targetDir = absPath
	}

	absOutputDir, err := filepath.Abs(outputDir)
	if err != nil {
		return fmt.Errorf("failed to resolve output path: %w", err)
	}

	fmt.Printf("Analyzing directory: %s\n", targetDir)
	fmt.Printf("Output directory: %s\n", absOutputDir)

	a := analyzer.New(targetDir, absOutputDir, excludeDirs)
	if err := a.Analyze(); err != nil {
		return fmt.Errorf("failed to analyze code: %w", err)
	}

	fmt.Printf("Documentation generation complete. Check: %s\n", absOutputDir)
	return nil
}
