// 69. Maximum Xor(最大 XOR)（中等）
// 題目：https://www.hackerrank.com/challenges/maximum-xor/problem
// 測試：go test ./practice/hackerrank/h69_maximum_xor

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maxXor(arr, queries []int) []int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, m int
	fmt.Fscan(in, &n)
	arr := readInts(in, n)
	fmt.Fscan(in, &m)
	for _, x := range maxXor(arr, readInts(in, m)) {
		fmt.Fprintln(out, x)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
