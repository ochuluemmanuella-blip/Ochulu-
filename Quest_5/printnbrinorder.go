package main

func printRune(r rune) {
	print(string(r))
}

func PrintNbrInOrder(n int) {
	if n == 0 {
		printRune('0')
		return
	}

	if n < 0 {
		n = -n
	}

	digitCount := [10]int{}

	for n > 0 {
		digit := n % 10
		digitCount[digit]++
		n = n / 10
	}

	for digit := 0; digit <= 9; digit++ {
		for i := 0; i < digitCount[digit]; i++ {
			printRune(rune(digit) + '0')
		}
	}
}

// func main() {
// 	PrintNbrInOrder(0)
// 	//printRune('\n')
// 	PrintNbrInOrder(321)
// 	//printRune('\n')
// 	PrintNbrInOrder(975310)
// 	//printRune('\n')
// 	PrintNbrInOrder(-521)
// 	//printRune('\n')
// }
