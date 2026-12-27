// 37. Max Array Sum(不相鄰元素最大和)（中等）
// 題目：https://www.hackerrank.com/challenges/max-array-sum/problem
// 測試：go test ./practice/hackerrank/h37_max_array_sum

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maxSubsetSum(arr []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, maxSubsetSum(readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
