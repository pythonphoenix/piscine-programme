package piscine

func Capitalize(s string) string {
	result := ""
	newWord := true

	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			if newWord {
				if r >= 'a' && r <= 'z' {
					r -= 32
				}
			} else {
				if r >= 'A' && r <= 'Z' {
					r += 32
				}
			}
			newWord = false
		} else if r >= '0' && r <= '9' {
			newWord = false
		} else {
			newWord = true
		}

		result += string(r)
	}
	return result
}
