package internal

import (
	"encoding/base64"
	"fmt"
	"strings"
)

type Encoder struct {
	encode func(string) string
	decode func(string) (string, error)
}

// ENCODERS ---------------------------------------------------------------

// List of available encoders
var Encoders = []Encoder{
	Base64Encoder(),
	OctalEncoder(),
	HexEncoder(),
	URLSafeBase64Encoder(),
	URLEncoder(),
	SumOfPythonCHR(),
}

// Names of available encoders
var EncoderNames = []string{
	"Base64",
	"Octal",
	"Hex",
	"URL-safe Base64",
	"URL Encoding",
	"Sum of python chr()",
}

func Base64Encoder() Encoder {
	return Encoder{
		encode: func(input string) string {
			return base64.StdEncoding.EncodeToString([]byte(input))
		},
		decode: func(input string) (string, error) {
			decoded, err := base64.StdEncoding.DecodeString(input)
			if err != nil {
				return "", err
			}
			return bytesToSafeString(decoded), nil
		},
	}
}

func OctalEncoder() Encoder {
	return Encoder{
		encode: func(input string) string {
			var result strings.Builder
			for i := 0; i < len(input); i++ {
				result.WriteString(fmt.Sprintf("\\%03o", input[i]))
			}
			return result.String()
		},
		decode: func(input string) (string, error) {
			var result strings.Builder
			parts := strings.Split(input, "\\")
			for _, part := range parts {
				if part == "" {
					continue
				}
				var code int
				_, err := fmt.Sscanf(part, "%3o", &code)
				if err != nil {
					return "", err
				}
				result.WriteByte(byte(code))
			}
			return result.String(), nil
		},
	}
}

func HexEncoder() Encoder {
	return Encoder{
		encode: func(input string) string {
			var result strings.Builder
			for i := 0; i < len(input); i++ {
				result.WriteString(fmt.Sprintf("\\x%02x", input[i]))
			}
			return result.String()
		},
		decode: func(input string) (string, error) {
			var result strings.Builder
			parts := strings.Split(input, "\\x")
			for i, part := range parts {
				if i == 0 && part == "" {
					continue
				}
				if part == "" {
					continue
				}
				var code int
				_, err := fmt.Sscanf(part, "%2x", &code)
				if err != nil {
					return "", err
				}
				result.WriteByte(byte(code))
			}
			return result.String(), nil
		},
	}
}

func URLSafeBase64Encoder() Encoder {
	return Encoder{
		encode: func(input string) string {
			return base64.URLEncoding.EncodeToString([]byte(input))
		},
		decode: func(input string) (string, error) {
			decoded, err := base64.URLEncoding.DecodeString(input)
			return string(decoded), err
		},
	}
}

func URLEncoder() Encoder {
	return Encoder{
		encode: func(input string) string {
			var result strings.Builder
			for i := 0; i < len(input); i++ {
				c := input[i]
				// Encode only non-alphanumeric characters
				if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
					result.WriteByte(c)
				} else {
					result.WriteString(fmt.Sprintf("%%%02X", c))
				}
			}
			return result.String()
		},
		decode: func(input string) (string, error) {
			var result strings.Builder
			parts := strings.Split(input, "%")
			for i, part := range parts {
				if i == 0 {
					result.WriteString(part)
					continue
				}
				if len(part) < 2 {
					return "", fmt.Errorf("invalid percent-encoding: %%%s", part)
				}
				var code int
				_, err := fmt.Sscanf(part[:2], "%02X", &code)
				if err != nil {
					return "", err
				}
				result.WriteByte(byte(code))
				result.WriteString(part[2:])
			}
			return result.String(), nil
		},
	}
}

func SumOfPythonCHR() Encoder {
	return Encoder{
		encode: func(input string) string {
			var result strings.Builder
			for i := 0; i < len(input); i++ {
				result.WriteString(fmt.Sprintf("chr(%d)+", input[i]))
			}
			encoded := result.String()
			// Remove trailing '+'
			if len(encoded) > 0 {
				encoded = encoded[:len(encoded)-1]
			}
			return encoded
		},
		decode: func(input string) (string, error) {
			var result strings.Builder
			// Split by '+' to get individual chr() calls
			chrCalls := strings.Split(input, "+")
			for _, call := range chrCalls {
				call = strings.TrimSpace(call)
				// Extract number from chr(number)
				if !strings.HasPrefix(call, "chr(") || !strings.HasSuffix(call, ")") {
					return "", fmt.Errorf("invalid chr format: %s", call)
				}
				numStr := call[4 : len(call)-1]
				var code int
				_, err := fmt.Sscanf(numStr, "%d", &code)
				if err != nil {
					return "", err
				}
				if code < 0 || code > 255 {
					return "", fmt.Errorf("invalid character code: %d", code)
				}
				result.WriteByte(byte(code))
			}
			return result.String(), nil
		},
	}
}

// Getter method to encode input using the encoder
func (e Encoder) Encode(input string) string {
	return e.encode(input)
}

// Getter method to decode input using the encoder
func (e Encoder) Decode(input string) (string, error) {
	return e.decode(input)
}
