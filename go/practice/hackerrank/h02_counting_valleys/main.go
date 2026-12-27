// 2. Counting Valleys(數山谷)（簡單）
// 題目：https://www.hackerrank.com/challenges/counting-valleys/problem
// 測試：go test ./practice/hackerrank/h02_counting_valleys

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func countingValleys(steps int, path string) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var steps int
	var path string
	fmt.Fscan(in, &steps, &path)
	fmt.Fprintln(out, countingValleys(steps, path))
}
