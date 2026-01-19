package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Clone clones a Git repository to a temporary directory and returns
// the path to the cloned directory along with a cleanup function.
func Clone(repoURL string) (string, func(), error) {
	tmpDir, err := os.MkdirTemp("", "docgen-repo-*")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	repoName := extractRepoName(repoURL)
	clonePath := filepath.Join(tmpDir, repoName)

	cmd := exec.Command("git", "clone", "--depth", "1", repoURL, clonePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("git clone failed: %w", err)
	}

	return clonePath, cleanup, nil
}

func extractRepoName(repoURL string) string {
	// Handle both HTTPS and SSH URLs
	// https://github.com/user/repo.git -> repo
	// git@github.com:user/repo.git -> repo
	url := strings.TrimSuffix(repoURL, ".git")

	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}

	// Fallback for SSH format
	if strings.Contains(url, ":") {
		parts = strings.Split(url, ":")
		if len(parts) > 1 {
			subParts := strings.Split(parts[1], "/")
			return subParts[len(subParts)-1]
		}
	}

	return "repo"
}
