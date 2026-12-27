// 20. Strings: Making Anagrams(讓兩字串成為變位字)（簡單）
// 題目：https://www.hackerrank.com/challenges/ctci-making-anagrams/problem
// 測試：go test ./practice/hackerrank/h20_making_anagrams

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func makeAnagram(a, b string) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var a, b string
	fmt.Fscan(in, &a, &b)
	fmt.Fprintln(out, makeAnagram(a, b))
}
