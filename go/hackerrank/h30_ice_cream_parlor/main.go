package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳兩個編號）
func whatFlavors(cost []int, money int) (int, int) {
	seen := make(map[int]int) // 價格 -> 第一次出現的位置（1-based）
	for i, c := range cost {
		if j, ok := seen[money-c]; ok {
			return j, i + 1 // 先出現的編號比較小
		}
		if _, ok := seen[c]; !ok {
			seen[c] = i + 1
		}
	}
	return 0, 0
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, money, n int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &money, &n)
		a, b := whatFlavors(readInts(in, n), money)
		fmt.Fprintln(out, a, b)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
