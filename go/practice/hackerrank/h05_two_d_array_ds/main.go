// 5. 2D Array - DS(二維陣列沙漏)（簡單）
// 題目：https://www.hackerrank.com/challenges/2d-array/problem
// 測試：go test ./practice/hackerrank/h05_two_d_array_ds

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func hourglassSum(arr [][]int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	arr := make([][]int, 6)
	for i := range arr {
		arr[i] = readInts(in, 6)
	}
	fmt.Fprintln(out, hourglassSum(arr))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
