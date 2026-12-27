// 67. Time Complexity: Primality(時間複雜度：質數判定)（中等）
// 題目：https://www.hackerrank.com/challenges/ctci-big-o/problem
// 測試：go test ./practice/hackerrank/h67_primality

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func primality(n int) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var p, n int
	fmt.Fscan(in, &p)
	for ; p > 0; p-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, primality(n))
	}
}
