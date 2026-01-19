package rag

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// CodeReader reads source code files from the repository
type CodeReader struct {
	repoPath string
}

// NewCodeReader creates a new CodeReader for the given repository path
func NewCodeReader(repoPath string) *CodeReader {
	return &CodeReader{repoPath: repoPath}
}

// ReadLines reads specific lines from a file
// lineStart and lineEnd are 1-indexed, inclusive
func (r *CodeReader) ReadLines(filePath string, lineStart, lineEnd int) (string, error) {
	// Convert doc file path to actual source path
	// e.g., "backend__internal__config__config_go.md" -> "backend/internal/config/config.go"
	sourcePath := convertDocPathToSourcePath(filePath)

	fullPath := filepath.Join(r.repoPath, sourcePath)

	file, err := os.Open(fullPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		if lineNum >= lineStart && lineNum <= lineEnd {
			lines = append(lines, scanner.Text())
		}
		if lineNum > lineEnd {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.Join(lines, "\n"), nil
}

// EnrichDocumentsWithCode adds actual source code to documents
func (r *CodeReader) EnrichDocumentsWithCode(docs []Document) []Document {
	for i := range docs {
		var code string
		var err error

		if docs[i].LineStart > 0 && docs[i].LineEnd > 0 {
			// Specific line range
			code, err = r.ReadLines(docs[i].FilePath, docs[i].LineStart, docs[i].LineEnd)
		} else {
			// Overview chunk (0-0): read first 100 lines as context
			code, err = r.ReadLines(docs[i].FilePath, 1, 100)
		}

		if err == nil && code != "" {
			docs[i].Code = code
		}
	}
	return docs
}

// convertDocPathToSourcePath converts documentation file path to source file path
// e.g., "backend__internal__config__config_go.md" -> "backend/internal/config/config.go"
func convertDocPathToSourcePath(docPath string) string {
	// Remove .md extension if present
	path := strings.TrimSuffix(docPath, ".md")

	// Replace __ with /
	path = strings.ReplaceAll(path, "__", "/")

	// Replace _go with .go, _ts with .ts, etc.
	path = strings.ReplaceAll(path, "_go", ".go")
	path = strings.ReplaceAll(path, "_ts", ".ts")
	path = strings.ReplaceAll(path, "_tsx", ".tsx")
	path = strings.ReplaceAll(path, "_js", ".js")
	path = strings.ReplaceAll(path, "_jsx", ".jsx")
	path = strings.ReplaceAll(path, "_py", ".py")
	path = strings.ReplaceAll(path, "_rs", ".rs")
	path = strings.ReplaceAll(path, "_java", ".java")
	path = strings.ReplaceAll(path, "_kt", ".kt")
	path = strings.ReplaceAll(path, "_swift", ".swift")
	path = strings.ReplaceAll(path, "_rb", ".rb")
	path = strings.ReplaceAll(path, "_php", ".php")
	path = strings.ReplaceAll(path, "_c", ".c")
	path = strings.ReplaceAll(path, "_cpp", ".cpp")
	path = strings.ReplaceAll(path, "_h", ".h")
	path = strings.ReplaceAll(path, "_hpp", ".hpp")

	return path
}
