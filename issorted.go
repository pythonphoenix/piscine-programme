package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}

	// Find initial direction (ignore equal elements)
	i := 0
	for i < len(a)-1 && f(a[i], a[i+1]) == 0 {
		i++
	}

	if i == len(a)-1 {
		return true
	}

	ascending := f(a[i], a[i+1]) < 0

	for j := i + 1; j < len(a)-1; j++ {
		cmp := f(a[j], a[j+1])

		if cmp == 0 {
			continue
		}

		if ascending && cmp > 0 {
			return false
		}
		if !ascending && cmp < 0 {
			return false
		}
	}

	return true
}
