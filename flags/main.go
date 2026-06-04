package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func sortString(s string) string {
	runes := []rune(s)

	for i := 0; i < len(runes)-1; i++ {
		for j := i + 1; j < len(runes); j++ {
			if runes[i] > runes[j] {
				runes[i], runes[j] = runes[j], runes[i]
			}
		}
	}

	return string(runes)
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		printStr("--insert")
		printStr("  -i")
		printStr("\t This flag inserts the string into the string passed as argument.")
		printStr("--order")
		printStr("  -o")
		printStr("\t This flag will behave like a boolean, if it is called it will order the argument.")
		return
	}

	insert := ""
	order := false
	word := ""

	for _, arg := range args {
		if len(arg) > 9 && arg[:9] == "--insert=" {
			insert = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insert = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			word = arg
		}
	}

	result := word + insert

	if order {
		result = sortString(result)
	}

	printStr(result)
}
