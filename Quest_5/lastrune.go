package main

func LastRune(s string) rune {
	runes := []rune(s)
	return runes[len(runes)-1]
}

// func main() {
// 	print(LastRune("Hello"))
// 	print(LastRune("salut"))
// 	print(LastRune("ola"))

// }
