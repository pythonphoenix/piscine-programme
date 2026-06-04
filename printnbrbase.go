package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
	}

	printBase(nbr, base)
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}

		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}

	return true
}

func printBase(nbr int, base string) {
	baseLen := len(base)

	if nbr <= -baseLen || nbr >= baseLen {
		printBase(nbr/baseLen, base)
	}

	index := nbr % baseLen

	if index < 0 {
		index = -index
	}

	z01.PrintRune(rune(base[index]))
}
