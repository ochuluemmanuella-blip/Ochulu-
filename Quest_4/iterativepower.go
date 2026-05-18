package main

func IterativePower(nb int, power int) int {
	if power < 0 {
		return 0
	}
	if power == 0 {

		return 1
	}
	if power == 1 {
		return nb
	}
	return nb * IterativePower(nb, power-1)
}

// func main() {
// 	fmt.Println(IterativePower(4, 3))
// }
