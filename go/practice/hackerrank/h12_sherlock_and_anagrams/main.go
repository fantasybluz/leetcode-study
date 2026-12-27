// 12. Sherlock and Anagrams(福爾摩斯與變位詞)（中等）
// 題目：https://www.hackerrank.com/challenges/sherlock-and-anagrams/problem
// 測試：go test ./practice/hackerrank/h12_sherlock_and_anagrams

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func sherlockAndAnagrams(s string) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	var s string
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &s)
		fmt.Fprintln(out, sherlockAndAnagrams(s))
	}
}
