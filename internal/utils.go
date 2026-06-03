package internal

import (
	"fmt"
	"strings"
)

// Wraps the input text to the specified width
func WrapText(text string, width int) string {
	if width <= 0 {
		return text
	}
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

// bytesToSafeString converts bytes to string, replacing non-printable chars
func bytesToSafeString(data []byte) string {
	var result strings.Builder
	for _, b := range data {
		if b == '\n' {
			result.WriteString("\\n")
		} else if b == '\r' {
			result.WriteString("\\r")
		} else if b == '\t' {
			result.WriteString("\\t")
		} else if b == '\x00' {
			result.WriteString("\\0")
		} else if b < 32 || b > 126 {
			// Non-printable ASCII, show as hex
			result.WriteString(fmt.Sprintf("\\x%02x", b))
		} else {
			result.WriteByte(b)
		}
	}
	return result.String()
}
