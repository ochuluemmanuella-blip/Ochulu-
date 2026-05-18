package main

func Fibbonacci(index int) int {
	if index < 0 {
		return -1
	}

	return Fibbonacci(index-1) + Fibbonacci(index-2)
}
