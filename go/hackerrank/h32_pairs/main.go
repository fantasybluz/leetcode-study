package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func pairs(k int, arr []int) int {
	set := make(map[int]bool, len(arr)) // 題目保證數字不重複
	for _, x := range arr {
		set[x] = true
	}
	cnt := 0
	for _, x := range arr {
		if set[x+k] {
			cnt++ // 只找比自己大 k 的，避免重複計算
		}
	}
	return cnt
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, pairs(k, readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
