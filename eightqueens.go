package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	solve(board, 0)
}

func solve(board [8]int, col int) {
	// If all 8 queens are placed
	if col == 8 {
		printBoard(board)
		return
	}

	// Try every row in current column
	for row := 0; row < 8; row++ {
		if isSafe(board, row, col) {
			board[col] = row
			solve(board, col+1)
		}
	}
}

func isSafe(board [8]int, row int, col int) bool {
	for i := 0; i < col; i++ {

		// Same row
		if board[i] == row {
			return false
		}

		// Diagonal check
		if abs(board[i]-row) == abs(i-col) {
			return false
		}
	}
	return true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func printBoard(board [8]int) {
	for i := 0; i < 8; i++ {
		z01.PrintRune(rune(board[i] + 1 + '0'))
	}
	z01.PrintRune('\n')
}
