package main

func Capitalise(s string) string {
	if len(s) == 0 {
		return ""
	}
	sl := []byte(s)

	if sl[0] >= 'a' && sl[0] <= 'z' {
		sl[0] -= 32
	}
	for i := 1; i < len(sl); i++ {
		if sl[i] >= 'A' && sl[i] <= 'z' {
			sl[i] += 32
		}
	}
	return string(sl)
}
