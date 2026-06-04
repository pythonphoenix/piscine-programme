package piscine

func Split(s, sep string) []string {
	count := 1

	// Count how many parts
	for i := 0; i <= len(s)-len(sep); i++ {
		match := true

		for j := 0; j < len(sep); j++ {
			if s[i+j] != sep[j] {
				match = false
				break
			}
		}

		if match {
			count++
			i += len(sep) - 1
		}
	}

	result := make([]string, count)

	start := 0
	index := 0

	// Split string
	for i := 0; i <= len(s)-len(sep); i++ {
		match := true

		for j := 0; j < len(sep); j++ {
			if s[i+j] != sep[j] {
				match = false
				break
			}
		}

		if match {
			result[index] = s[start:i]
			index++
			start = i + len(sep)
			i += len(sep) - 1
		}
	}

	result[index] = s[start:]

	return result
}
