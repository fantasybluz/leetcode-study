// 36. Making Candies(做糖果)（困難）
// 題目：https://www.hackerrank.com/challenges/making-candies/problem
// 測試：go test ./practice/hackerrank/h36_making_candies

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minimumPasses(m, w, p, n int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var m, w, p, n int
	fmt.Fscan(in, &m, &w, &p, &n)
	fmt.Fprintln(out, minimumPasses(m, w, p, n))
}
