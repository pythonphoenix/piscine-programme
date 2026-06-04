package piscine

func SplitWhiteSpaces(s string) []string {
	count := 0
	inWord := false

	// Count words
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\n' && s[i] != '\t' {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}

	result := make([]string, count)

	word := ""
	index := 0

	// Fill slice
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\n' && s[i] != '\t' {
			word += string(s[i])
		} else {
			if word != "" {
				result[index] = word
				index++
				word = ""
			}
		}
	}

	if word != "" {
		result[index] = word
	}

	return result
}
