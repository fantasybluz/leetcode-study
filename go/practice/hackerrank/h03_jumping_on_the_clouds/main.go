// 3. Jumping on the Clouds(跳雲朵)（簡單）
// 題目：https://www.hackerrank.com/challenges/jumping-on-the-clouds/problem
// 測試：go test ./practice/hackerrank/h03_jumping_on_the_clouds

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func jumpingOnClouds(c []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, jumpingOnClouds(readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
