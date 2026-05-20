package main

func IsNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// func main() {
// 	fmt.Println(IsNumeric("010203"))
// 	fmt.Println(IsNumeric("01,02,03"))
// }
