package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "\n"
	}

	usable := 0
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			usable++
		}
	}

	if usable == 0 {
		return "\n"
	}

	if usable < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0
	for i < len(str) {
		chunk := ""
		for i < len(str) && len(chunk) < 5 {
			if str[i] != ' ' {
				chunk += string(str[i])
			}
			i++
		}

		if len(chunk) == 0 {
			break
		}

		if len(result) > 0 {
			result += " "
		}
		result += chunk

		if i < len(str) {
			i++
		}
	}

	return result + "\n"
}
