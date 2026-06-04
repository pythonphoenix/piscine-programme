package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	// Check minimum arguments
	if len(args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s -c <number> <file1> [file2...]\n", os.Args[0])
		os.Exit(1)
	}

	// Check for -c flag
	if args[0] != "-c" {
		fmt.Fprintf(os.Stderr, "Error: First argument must be -c\n")
		os.Exit(1)
	}

	// Parse the byte count
	byteCount := 0
	fmt.Sscanf(args[1], "%d", &byteCount)
	if byteCount <= 0 {
		fmt.Fprintf(os.Stderr, "Error: Byte count must be positive\n")
		os.Exit(1)
	}

	files := args[2:]
	hasError := false

	for i, filename := range files {
		// Read the entire file
		content, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: no such file or directory\n", filename)
			hasError = true
			continue
		}

		// Print header if multiple files
		if len(files) > 1 {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", filename)
		}

		// Calculate starting position for last N bytes
		start := len(content) - byteCount
		if start < 0 {
			start = 0
		}

		// Print the last N bytes
		fmt.Printf("%s", content[start:])
	}

	if hasError {
		os.Exit(1)
	}
}
