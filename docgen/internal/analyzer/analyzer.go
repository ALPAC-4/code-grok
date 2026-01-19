package analyzer

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Analyzer handles code analysis using Claude CLI
type Analyzer struct {
	targetDir   string
	outputDir   string
	excludeDirs []string
}

// New creates a new Analyzer for the given directory
func New(targetDir, outputDir string, excludeDirs []string) *Analyzer {
	return &Analyzer{
		targetDir:   targetDir,
		outputDir:   outputDir,
		excludeDirs: excludeDirs,
	}
}

// Analyze runs Claude CLI to analyze the codebase and generate documentation
// Claude writes documentation files directly to the output directory
func (a *Analyzer) Analyze() error {
	// Ensure output directory exists
	if err := os.MkdirAll(a.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	excludeStr := ""
	if len(a.excludeDirs) > 0 {
		excludeStr = "\n\nAdditional exclusions (skip these): " + strings.Join(a.excludeDirs, ", ")
	}

	prompt := fmt.Sprintf(analyzePrompt, a.outputDir, excludeStr)
	fullPrompt := fmt.Sprintf("%s\n\n%s", systemPrompt, prompt)

	cmd := exec.Command("claude", "-p", "--permission-mode", "bypassPermissions", fullPrompt)
	cmd.Dir = a.targetDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("claude CLI failed: %w\nstderr: %s", err, stderr.String())
	}

	return nil
}
