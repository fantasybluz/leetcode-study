package p0051

import "bytes"

func solveNQueens(n int) [][]string {
	res := [][]string{}
	board := make([][]byte, n)
	for i := range board {
		board[i] = bytes.Repeat([]byte{'.'}, n)
	}
	cols := make([]bool, n)
	diag1, diag2 := make([]bool, 2*n-1), make([]bool, 2*n-1)
	var backtrack func(row int)
	backtrack = func(row int) {
		if row == n {
			sol := make([]string, n)
			for i, r := range board {
				sol[i] = string(r)
			}
			res = append(res, sol)
			return
		}
		for col := 0; col < n; col++ {
			d1, d2 := row-col+n-1, row+col // 兩條斜線的編號
			if cols[col] || diag1[d1] || diag2[d2] {
				continue
			}
			board[row][col] = 'Q'
			cols[col], diag1[d1], diag2[d2] = true, true, true
			backtrack(row + 1)
			board[row][col] = '.' // 回溯
			cols[col], diag1[d1], diag2[d2] = false, false, false
		}
	}
	backtrack(0)
	return res
}
