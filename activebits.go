package piscine

// import "fmt"

func ActiveBits(n int) int {
	count := 0
	bitVal := uint(n)

	for bitVal > 0 {
		count += int(bitVal & 1)
		bitVal >>= 1
	}
	return count
}

// func main() {
// 	fmt.Println(ActiveBits(7))
// }
