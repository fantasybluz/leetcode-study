package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// HackerRank 上只要實作這個函式
func crosswordPuzzle(crossword []string, wordsStr string) []string {
	type slot struct{ r, c, dr, dc, length int }
	rows, cols := len(crossword), len(crossword[0])
	grid := make([][]byte, rows)
	for r := range grid {
		grid[r] = []byte(crossword[r]) // string 不能改，轉成 []byte 才能填字
	}
	blank := func(r, c int) bool { return r >= 0 && c >= 0 && r < rows && c < cols && grid[r][c] == '-' }
	// 找出所有長度至少 2 的連續空格（橫的、直的）
	slots := []slot{}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			for _, d := range [][2]int{{0, 1}, {1, 0}} {
				if !blank(r, c) || blank(r-d[0], c-d[1]) {
					continue // 不是空格，或不是這段空格的起點
				}
				length := 0
				for blank(r+d[0]*length, c+d[1]*length) {
					length++
				}
				if length >= 2 {
					slots = append(slots, slot{r, c, d[0], d[1], length})
				}
			}
		}
	}
	words := strings.Split(wordsStr, ";")
	used := make([]bool, len(words))
	fits := func(s slot, w string) bool {
		if len(w) != s.length {
			return false
		}
		for i := range w {
			if g := grid[s.r+s.dr*i][s.c+s.dc*i]; g != '-' && g != w[i] {
				return false // 已填的字母必須一致
			}
		}
		return true
	}
	var solve func(idx int) bool
	solve = func(idx int) bool {
		if idx == len(slots) {
			return true
		}
		s := slots[idx]
		for j, w := range words {
			if used[j] || !fits(s, w) {
				continue
			}
			changed := []int{} // 記下這次真正寫入的格子，回溯時只還原這些
			for i := range w {
				if r, c := s.r+s.dr*i, s.c+s.dc*i; grid[r][c] == '-' {
					grid[r][c] = w[i]
					changed = append(changed, i)
				}
			}
			used[j] = true
			if solve(idx + 1) {
				return true
			}
			used[j] = false
			for _, i := range changed {
				grid[s.r+s.dr*i][s.c+s.dc*i] = '-'
			}
		}
		return false
	}
	solve(0)
	res := make([]string, rows)
	for r := range grid {
		res[r] = string(grid[r])
	}
	return res
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	crossword := make([]string, 10)
	for i := range crossword {
		fmt.Fscan(in, &crossword[i])
	}
	var words string
	fmt.Fscan(in, &words)
	for _, row := range crosswordPuzzle(crossword, words) {
		fmt.Fprintln(out, row)
	}
}
