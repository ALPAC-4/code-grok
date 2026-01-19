package indexer

import (
	"regexp"
	"strconv"
	"strings"
)

// Chunk represents a piece of a document
type Chunk struct {
	Content   string
	FilePath  string
	Section   string
	Index     int
	LineStart int
	LineEnd   int
}

// ChunkDocument splits a document into semantic chunks based on markdown structure
// Each ## Overview becomes one chunk, each ### Component becomes one chunk
func ChunkDocument(content, filePath string) []Chunk {
	var chunks []Chunk
	chunkIndex := 0

	// Extract source file path from document title (# path/to/file.go)
	sourceFilePath := extractSourceFilePathFromTitle(content)
	if sourceFilePath == "" {
		sourceFilePath = filePath // fallback to markdown filename
	}

	// 1. Extract ## Overview section (if exists)
	overview := extractOverview(content)
	if overview != "" {
		chunks = append(chunks, Chunk{
			Content:  overview,
			FilePath: sourceFilePath,
			Section:  "Overview",
			Index:    chunkIndex,
		})
		chunkIndex++
	}

	// 2. Split by ### components
	components := splitByComponents(content)
	for _, comp := range components {
		if strings.TrimSpace(comp.content) == "" {
			continue
		}
		lineStart, lineEnd := extractLineNumbers(comp.content)
		// Try to extract source file path from Location field
		compSourcePath := extractSourceFilePath(comp.content)
		if compSourcePath == "" {
			compSourcePath = sourceFilePath
		}
		chunks = append(chunks, Chunk{
			Content:   comp.content,
			FilePath:  compSourcePath,
			Section:   comp.name,
			Index:     chunkIndex,
			LineStart: lineStart,
			LineEnd:   lineEnd,
		})
		chunkIndex++
	}

	return chunks
}

type component struct {
	name    string
	content string
}

// extractOverview extracts the ## Overview section from the document
func extractOverview(content string) string {
	// Find ## Overview section
	overviewPattern := regexp.MustCompile(`(?m)^##\s+Overview\s*\n([\s\S]*?)(?:^##\s+|\z)`)
	match := overviewPattern.FindStringSubmatch(content)
	if len(match) > 1 {
		overview := strings.TrimSpace(match[1])
		if overview != "" {
			return "## Overview\n" + overview
		}
	}
	return ""
}

// splitByComponents splits the document by ### headers
func splitByComponents(content string) []component {
	// Match ### headers
	headerPattern := regexp.MustCompile(`(?m)^###\s+(.+)$`)
	matches := headerPattern.FindAllStringSubmatchIndex(content, -1)

	if len(matches) == 0 {
		return nil
	}

	var components []component

	for i, match := range matches {
		// Extract component name
		name := content[match[2]:match[3]]

		// Extract content from this header to next header (or end)
		startIdx := match[0]
		var endIdx int
		if i+1 < len(matches) {
			endIdx = matches[i+1][0]
		} else {
			endIdx = len(content)
		}

		compContent := strings.TrimSpace(content[startIdx:endIdx])
		if compContent != "" {
			components = append(components, component{
				name:    name,
				content: compContent,
			})
		}
	}

	return components
}

// extractLineNumbers extracts line numbers from component content
// Looks for patterns like (L17-L27) in header or :17-27 in Location field
func extractLineNumbers(content string) (int, int) {
	// Try to find (L{start}-L{end}) pattern in header
	headerPattern := regexp.MustCompile(`\(L(\d+)-L(\d+)\)`)
	if match := headerPattern.FindStringSubmatch(content); len(match) == 3 {
		start, _ := strconv.Atoi(match[1])
		end, _ := strconv.Atoi(match[2])
		return start, end
	}

	// Try to find :start-end pattern in Location field
	locationPattern := regexp.MustCompile(`:(\d+)-(\d+)`)
	if match := locationPattern.FindStringSubmatch(content); len(match) == 3 {
		start, _ := strconv.Atoi(match[1])
		end, _ := strconv.Atoi(match[2])
		return start, end
	}

	return 0, 0
}

// extractSourceFilePath extracts the actual source file path from content
// Looks for **Location**: `path/to/file.go:line-line` pattern
func extractSourceFilePath(content string) string {
	// Match **Location**: `filepath:lines` pattern
	locationPattern := regexp.MustCompile(`\*\*Location\*\*:\s*` + "`" + `([^:` + "`" + `]+)`)
	if match := locationPattern.FindStringSubmatch(content); len(match) > 1 {
		return match[1]
	}
	return ""
}

// extractSourceFilePathFromTitle extracts source file path from document title
// Looks for # path/to/file.go pattern at the start of the document
func extractSourceFilePathFromTitle(content string) string {
	// Match first line: # path/to/file.ext
	titlePattern := regexp.MustCompile(`(?m)^#\s+(\S+\.\w+)\s*$`)
	if match := titlePattern.FindStringSubmatch(content); len(match) > 1 {
		return match[1]
	}
	return ""
}
