package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	all := []rune{}

	for _, arg := range args {
		for _, r := range arg {
			if isVowel(r) {
				all = append(all, r)
			}
		}
	}

	v := len(all) - 1

	for a, arg := range args {
		runes := []rune(arg)

		for i, r := range runes {
			if isVowel(r) {
				runes[i] = all[v]
				v--
			}
		}

		for _, r := range runes {
			z01.PrintRune(r)
		}

		if a != len(args)-1 {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')
}

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}
