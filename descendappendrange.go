package piscine

// import (
// 	"fmt"
// )

func DescendAppendRange(max, min int) []int {
	if max <= min {
		return []int{}
	}

	var result []int
	for i := max; i > min; i-- {
		result = append(result, i)
	}
	return result
}

// func main() {
// 	fmt.Println(DescendAppendRange(10, 5))
// 	fmt.Println(DescendAppendRange(5, 10))
// }
