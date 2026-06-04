package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}

	var arr [100000]int

	i := 0
	for n := min; n < max; n++ {
		arr[i] = n
		i++
	}

	return arr[:i]
}
