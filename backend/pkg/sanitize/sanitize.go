package sanitize

import (
	"html"
	"regexp"
	"strings"
)

var (
	multipleSpaces = regexp.MustCompile(`\s+`)
	scriptTags     = regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	htmlTags       = regexp.MustCompile(`<[^>]+>`)
)

// String sanitizes user input string
func String(s string) string {
	// Trim whitespace
	s = strings.TrimSpace(s)

	// Remove script tags
	s = scriptTags.ReplaceAllString(s, "")

	// Escape HTML entities
	s = html.EscapeString(s)

	// Normalize whitespace (collapse multiple spaces)
	s = multipleSpaces.ReplaceAllString(s, " ")

	return s
}

// StripHTML removes all HTML tags from a string
func StripHTML(s string) string {
	return htmlTags.ReplaceAllString(s, "")
}

// Email normalizes email address
func Email(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// URL sanitizes URL input
func URL(url string) string {
	url = strings.TrimSpace(url)

	// Basic URL validation - must start with http:// or https://
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return ""
	}

	return url
}

// Markdown sanitizes markdown content while preserving formatting
func Markdown(s string) string {
	// Trim whitespace
	s = strings.TrimSpace(s)

	// Remove script tags
	s = scriptTags.ReplaceAllString(s, "")

	// For markdown, we don't escape HTML as it may contain intentional formatting
	// but we do remove dangerous tags

	return s
}
