package main

import (
	"os"
)

const (
	MaxInt64 = 1<<63 - 1
	MinInt64 = -1 << 63
)

func atoi(s string) (int64, bool) {
	sign := int64(1)
	i := 0
	var n int64

	if s == "" {
		return 0, false
	}

	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}

	if i >= len(s) {
		return 0, false
	}

	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		d := int64(s[i] - '0')

		// overflow check during parsing
		if sign == 1 && (n > (MaxInt64-d)/10) {
			return 0, false
		}
		if sign == -1 && (-n < (MinInt64+d)/10) {
			return 0, false
		}

		n = n*10 + d
	}

	return n * sign, true
}

func putStr(s string) {
	os.Stdout.WriteString(s)
}

func putNbr(n int64) {
	if n < 0 {
		os.Stdout.Write([]byte("-"))
		n = -n
	}

	if n >= 10 {
		putNbr(n / 10)
	}
	os.Stdout.Write([]byte{byte(n%10) + '0'})
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := atoi(os.Args[1])
	op := os.Args[2]
	b, ok2 := atoi(os.Args[3])

	if !ok1 || !ok2 {
		return
	}

	switch op {

	case "+":
		if (b > 0 && a > MaxInt64-b) || (b < 0 && a < MinInt64-b) {
			return
		}
		putNbr(a + b)

	case "-":
		if (b < 0 && a > MaxInt64+b) || (b > 0 && a < MinInt64+b) {
			return
		}
		putNbr(a - b)

	case "*":
		if a != 0 && b != 0 {
			if a > MaxInt64/b || a < MinInt64/b {
				return
			}
		}
		putNbr(a * b)

	case "/":
		if b == 0 {
			putStr("No division by 0" + "\n")
			return
		}
		putNbr(a / b)

	case "%":
		if b == 0 {
			putStr("No modulo by 0" + "\n")
			return
		}
		putNbr(a % b)

	default:
		return
	}

	putStr("\n")
}
