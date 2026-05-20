package main

func ToUpper(s string) string {
	str := []rune(s)
	for _, r := range s {
		if r >= 'a' || r <= 'z' {
			str[r] = r - 32
		}
	}
	return string(str)
}
