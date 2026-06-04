package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	items := make(map[string]int)
	result := ""

	for _, count := range str {
		if count == ' ' {
			items[result]++
			result = ""
		} else {
			result += string(count)
		}
	}
	items[result]++
	return items
}

// func main() {
// 	summary := "Burger Water Carrot Coffee Water Water Chips Carrot Carrot Burger Carrot Water"
// 	for index, element := range ShoppingSummaryCounter(summary) {
// 		fmt.Println(index, "=>", element)
// 	}
// }
