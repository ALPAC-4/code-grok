package handler

import (
	"bufio"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CodeHandler struct {
	repoPath string
}

func NewCodeHandler(repoPath string) *CodeHandler {
	return &CodeHandler{repoPath: repoPath}
}

type CodeResponse struct {
	FilePath   string `json:"file_path"`
	Language   string `json:"language"`
	Content    string `json:"content"`
	LineStart  int    `json:"line_start"`
	LineEnd    int    `json:"line_end"`
	TotalLines int    `json:"total_lines"`
}

func (h *CodeHandler) GetCode(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path is required"})
		return
	}

	start, _ := strconv.Atoi(c.DefaultQuery("start", "1"))
	end, _ := strconv.Atoi(c.DefaultQuery("end", "0"))
	context, _ := strconv.Atoi(c.DefaultQuery("context", "5"))

	// Path validation (prevent path traversal)
	if !isValidPath(path) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid path"})
		return
	}

	fullPath := filepath.Join(h.repoPath, path)

	// Verify path is within repo directory
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid path"})
		return
	}
	absRepoPath, _ := filepath.Abs(h.repoPath)
	if !strings.HasPrefix(absPath, absRepoPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid path"})
		return
	}

	// Check if file exists
	stat, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if stat.IsDir() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path is a directory"})
		return
	}

	// Check for binary files
	if isBinaryFile(fullPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "binary files are not supported"})
		return
	}

	// Calculate line range with context
	lineStart := max(1, start-context)
	var lineEnd int
	if end == 0 {
		lineEnd = 0 // 0 means read to end of file
	} else {
		lineEnd = end + context
	}

	content, totalLines, err := readFileLines(fullPath, lineStart, lineEnd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Adjust lineEnd if it was 0 (meaning read to end)
	if end == 0 {
		lineEnd = totalLines
	} else {
		lineEnd = min(lineEnd, totalLines)
	}

	c.JSON(http.StatusOK, CodeResponse{
		FilePath:   path,
		Language:   detectLanguage(path),
		Content:    content,
		LineStart:  lineStart,
		LineEnd:    lineEnd,
		TotalLines: totalLines,
	})
}

func isValidPath(path string) bool {
	// Block path traversal attempts
	if strings.Contains(path, "..") {
		return false
	}
	// Block absolute paths
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, "\\") {
		return false
	}
	return true
}

func detectLanguage(path string) string {
	ext := filepath.Ext(path)
	languages := map[string]string{
		".ts":    "typescript",
		".tsx":   "typescript",
		".js":    "javascript",
		".jsx":   "javascript",
		".go":    "go",
		".py":    "python",
		".rs":    "rust",
		".java":  "java",
		".c":     "c",
		".cpp":   "cpp",
		".h":     "c",
		".hpp":   "cpp",
		".rb":    "ruby",
		".php":   "php",
		".swift": "swift",
		".kt":    "kotlin",
		".scala": "scala",
		".cs":    "csharp",
		".md":    "markdown",
		".json":  "json",
		".yaml":  "yaml",
		".yml":   "yaml",
		".xml":   "xml",
		".html":  "html",
		".css":   "css",
		".scss":  "scss",
		".sql":   "sql",
		".sh":    "bash",
		".bash":  "bash",
	}
	if lang, ok := languages[ext]; ok {
		return lang
	}
	return "plaintext"
}

func readFileLines(path string, start, end int) (string, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		if lineNum >= start && (end == 0 || lineNum <= end) {
			lines = append(lines, scanner.Text())
		}
	}

	if err := scanner.Err(); err != nil {
		return "", 0, err
	}

	return strings.Join(lines, "\n"), lineNum, nil
}

func isBinaryFile(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	// Read first 512 bytes to check for binary content
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil {
		return false
	}

	// Check for null bytes (common in binary files)
	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return true
		}
	}
	return false
}
