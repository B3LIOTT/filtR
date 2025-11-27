package internal

import "strings"

// Wraps the input text to the specified width
func WrapText(text string, width int) string {
	if len(text) <= width {
		return text
	}

	var result strings.Builder
	for i := 0; i < len(text); i += width {
		end := i + width
		if end > len(text) {
			end = len(text)
		}
		result.WriteString(text[i:end])
		if end < len(text) {
			result.WriteString("\n")
		}
	}
	return result.String()
}
