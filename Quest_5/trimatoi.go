package main

func TrimAtoi(s string) int {

	result := 0
	negative := false

	for _, r := range s {
		if r == '-' {
			negative = true
		} else if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		}
	}

	if negative {
		return -result
	}
	return result
}
