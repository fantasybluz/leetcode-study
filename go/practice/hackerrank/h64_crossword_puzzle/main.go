// 64. Crossword Puzzle(填字遊戲)（中等）
// 題目：https://www.hackerrank.com/challenges/crossword-puzzle/problem
// 測試：go test ./practice/hackerrank/h64_crossword_puzzle

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func crosswordPuzzle(crossword []string, wordsStr string) []string {
	panic("TODO: 在這裡寫你的解法")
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
