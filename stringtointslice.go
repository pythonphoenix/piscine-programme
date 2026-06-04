package piscine

// import "fmt"

func StringToIntSlice(str string) []int {
	var intNum []int

	for _, charInt := range str {
		intNum = append(intNum, int(charInt))
	}
	return intNum
}

// func main() {
// 	fmt.Println(StringToIntSlice("A quick brown fox jumps over the lazy dog"))
// 	fmt.Println(StringToIntSlice("Converted this string into an int"))
// 	fmt.Println(StringToIntSlice("hello THERE"))
// }
