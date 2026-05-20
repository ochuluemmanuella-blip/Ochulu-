package main

func ToLower(s string) string {
	str := []rune(s)
	for _, r := range s {
		if r >= 'A' || r <= 'Z' {
			str[r] = r + 32
		}
	}
	return string(str)
}
