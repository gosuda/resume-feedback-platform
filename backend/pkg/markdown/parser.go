package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
)

type ParsedParagraph struct {
	Index   int
	Content string
}

// ParseParagraphs splits content by "---" (horizontal rule) dividers.
// Each section between dividers becomes a paragraph/section for feedback.
// If no dividers are found, the entire content becomes a single section.
func ParseParagraphs(content string) []ParsedParagraph {
	var paragraphs []ParsedParagraph

	// Split by horizontal rule patterns: ---, ***, ___
	// These must be on their own line with optional whitespace
	sections := splitBySectionDividers(content)

	for i, section := range sections {
		text := strings.TrimSpace(section)
		if text != "" {
			paragraphs = append(paragraphs, ParsedParagraph{
				Index:   i,
				Content: text,
			})
		}
	}

	// If no sections found, treat entire content as one section
	if len(paragraphs) == 0 {
		text := strings.TrimSpace(content)
		if text != "" {
			paragraphs = append(paragraphs, ParsedParagraph{
				Index:   0,
				Content: text,
			})
		}
	}

	return paragraphs
}

// splitBySectionDividers splits content by markdown horizontal rules (---, ***, ___)
func splitBySectionDividers(content string) []string {
	lines := strings.Split(content, "\n")
	var sections []string
	var currentSection strings.Builder

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Check for horizontal rule: at least 3 of the same char (-, *, _)
		if isHorizontalRule(trimmed) {
			if currentSection.Len() > 0 {
				sections = append(sections, currentSection.String())
				currentSection.Reset()
			}
		} else {
			if currentSection.Len() > 0 {
				currentSection.WriteString("\n")
			}
			currentSection.WriteString(line)
		}
	}

	// Don't forget the last section
	if currentSection.Len() > 0 {
		sections = append(sections, currentSection.String())
	}

	return sections
}

// isHorizontalRule checks if a line is a markdown horizontal rule
func isHorizontalRule(line string) bool {
	if len(line) < 3 {
		return false
	}

	// Remove all spaces
	noSpaces := strings.ReplaceAll(line, " ", "")
	if len(noSpaces) < 3 {
		return false
	}

	// Check if all characters are the same and valid (-, *, _)
	firstChar := noSpaces[0]
	if firstChar != '-' && firstChar != '*' && firstChar != '_' {
		return false
	}

	for _, c := range noSpaces {
		if byte(c) != firstChar {
			return false
		}
	}

	return true
}

func ToHTML(content string) string {
	var buf bytes.Buffer
	md := goldmark.New()
	if err := md.Convert([]byte(content), &buf); err != nil {
		return content
	}
	return buf.String()
}
