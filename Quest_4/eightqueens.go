package main

import "fmt"

func EightQueens() {
	queens := make([]int, 8)
	solve(queens, 0)
}

func solve(queens []int, col int) {
	if col == 8 {
		for _, row := range queens {
			fmt.Print(row + 1)
		}
		fmt.Println()
		return
	}
	for row := 0; row < 8; row++ {
		if isSafe(queens, col, row) {
			queens[col] = row
			solve(queens, col+1)
		}
	}
}

func isSafe(queens []int, col, row int) bool {
	for c := 0; c < col; c++ {
		r := queens[c]
		if r == row || r-c == row-col || r+c == row+col {
			return false
		}
	}
	return true
}
