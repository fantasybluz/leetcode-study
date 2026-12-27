// 43. Largest Rectangle(最大矩形面積)（中等）
// 題目：https://www.hackerrank.com/challenges/largest-rectangle/problem
// 測試：go test ./practice/hackerrank/h43_largest_rectangle

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func largestRectangle(h []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, largestRectangle(readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
