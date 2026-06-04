package piscine

// import "fmt"

func JumpOver(str string) string {
	result := ""
	if len(str) == 0 || len(str) < 3 {
		return "\n"
	}

	for i := 2; i < len(str); i += 3 {
		if str[i] != ' ' {
			result += string(str[i])
		}
	}

	return result + "\n"
}

// func main() {
// 	fmt.Print(JumpOver("1010101010"))
// 	fmt.Print(JumpOver(""))
// 	fmt.Print(JumpOver("t w e l v e"))
// 	fmt.Print(JumpOver("12"))
// }
