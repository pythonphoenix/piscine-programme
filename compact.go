package piscine

// import (
// 	"fmt"
// )

func Compact(ptr *[]string) int {
	comp := []string{}

	for i := 0; i < len(*ptr); i++ {
		if (*ptr)[i] != "" {
			comp = append(comp, (*ptr)[i])
		}
	}
	*ptr = []string{}
	for _, v := range comp {
		*ptr = append(*ptr, v)
	}

	return len(*ptr)
}

// const N = 6

// func main() {
// 	a := make([]string, N)
// 	a[0] = "a"
// 	a[2] = "b"
// 	a[4] = "c"

// 	for _, v := range a {
// 		fmt.Println(v)
// 	}

// 	fmt.Println("Size after compacting:", Compact(&a))

// 	for _, v := range a {
// 		fmt.Println(v)
// 	}
// }
