// 29. Reverse Shuffle Merge(反轉洗牌合併)（進階）
// 題目：https://www.hackerrank.com/challenges/reverse-shuffle-merge/problem
// 測試：go test ./practice/hackerrank/h29_reverse_shuffle_merge

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func reverseShuffleMerge(s string) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s string
	fmt.Fscan(in, &s)
	fmt.Fprintln(out, reverseShuffleMerge(s))
}
