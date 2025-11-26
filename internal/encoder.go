package internal

import (
	"encoding/base64"
	"fmt"
	"strings"
)

type Encoder struct {
	encode func(string) string
	//decode func(string) (string, error)
}

// ENCODERS ---------------------------------------------------------------

// Encoders is a map of encoder name -> Encoder implementation.
// Use Encoders[name].Encode(s) to encode a string, or iterate over
// EncoderNames for a stable ordering.
var Encoders = []Encoder{
	Base64Encoder(),
	OctalEncoder(),
	HexEncoder(),
	URLSafeBase64Encoder(),
	URLEncoder(),
	SumOfPythonCHR(),
}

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
	}
}

func URLSafeBase64Encoder() Encoder {
	return Encoder{
		encode: func(input string) string {
			return base64.URLEncoding.EncodeToString([]byte(input))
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
	}
}

// -------------------------------------------------------------------------

func (e Encoder) Encode(input string) string {
	return e.encode(input)
}
