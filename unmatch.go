package piscine

func Unmatch(a []int) int {
	if len(a) == 0 {
		return -1
	}
	for i := 0; i < len(a); i++ {
		count := 0
		for j := 0; j < len(a); j++ {
			if a[i] == a[j] && i != j {
				count++
			}
		}
		if count%2 == 0 {
			return a[i]
		}
	}
	return -1
}
