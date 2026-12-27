// 10. Hash Tables: Ransom Note(勒索信)（簡單）
// 題目：https://www.hackerrank.com/challenges/ctci-ransom-note/problem
// 測試：go test ./practice/hackerrank/h10_ransom_note

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳字串）
func checkMagazine(magazine, note []string) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var m, n int
	fmt.Fscan(in, &m, &n)
	magazine, note := make([]string, m), make([]string, n)
	for i := range magazine {
		fmt.Fscan(in, &magazine[i])
	}
	for i := range note {
		fmt.Fscan(in, &note[i])
	}
	fmt.Fprintln(out, checkMagazine(magazine, note))
}
