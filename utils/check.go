package check

func CheckLuhn(s string) bool {
	sum := 0
	double := len(s)%2 == 0
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		digit := int(s[i] - '0')

		if (i%2 == 0) == double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
	}

	return sum%10 == 0 && sum != 0
}
