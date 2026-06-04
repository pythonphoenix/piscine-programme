package main

import (
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	// No arguments
	if len(args) == 0 {
		io.WriteString(os.Stdout, "File name missing\n")
		return
	}

	// More than one argument
	if len(args) > 1 {
		io.WriteString(os.Stdout, "Too many arguments\n")
		return
	}

	// Exactly one argument
	file, err := os.Open(args[0])
	if err != nil {
		// The subject does NOT specify error output for unreadable files,
		// so we do nothing (same behavior as the official solutions).
		return
	}
	defer file.Close()

	// Print file content
	io.Copy(os.Stdout, file)
}
