package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"filtR/internal"
)

func main() {
	encoderFlag := flag.String("e", "Base64", "Encoder to use (Base64, Octal, Hex, URL-safe Base64, URL Encoding, Sum of python chr())")
	decodeFlag := flag.Bool("d", false, "Decode instead of encode")
	listFlag := flag.Bool("l", false, "List available encoders")

	flag.Parse()

	if *listFlag {
		for _, name := range internal.EncoderNames {
			fmt.Println(name)
		}
		return
	}

	input := strings.Join(flag.Args(), " ")
	if input == "" {
		// Read from stdin if no args
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			var stdinInput []byte
			stdinInput, _ = os.ReadFile(os.Stdin.Name())
			input = string(stdinInput)
		}
	}

	if input == "" {
		fmt.Println("Usage: filtr-cli [-e encoder] [-d] <text>")
		os.Exit(1)
	}

	// Find encoder
	var selectedEncoder internal.Encoder
	found := false
	for i, name := range internal.EncoderNames {
		if strings.EqualFold(name, *encoderFlag) {
			selectedEncoder = internal.Encoders[i]
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Encoder '%s' not found. Available: %v\n", *encoderFlag, internal.EncoderNames)
		os.Exit(1)
	}

	if *decodeFlag {
		decoded, err := selectedEncoder.Decode(input)
		if err != nil {
			fmt.Printf("Error decoding: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(decoded)
	} else {
		fmt.Print(selectedEncoder.Encode(input))
	}
}
