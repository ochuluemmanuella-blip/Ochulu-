package main

func FirstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}
// func main() {
// 	print(FirstRune("Hello"))
// 	print(FirstRune("salut"))
// 	print(FirstRune("ola"))

// }
