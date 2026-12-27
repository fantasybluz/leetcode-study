package main

import (
	"bufio"
	"fmt"
	"os"
)

// 排序 a，回傳逆序對數；tmp 是和 a 一樣長的暫存空間
func sortCount(a, tmp []int) int {
	if len(a) <= 1 {
		return 0
	}
	mid := len(a) / 2
	inv := sortCount(a[:mid], tmp[:mid]) + sortCount(a[mid:], tmp[mid:])
	i, j := 0, mid
	for k := range tmp {
		if j == len(a) || (i < mid && a[i] <= a[j]) { // 相等不算逆序，所以用 <=
			tmp[k] = a[i]
			i++
		} else {
			inv += mid - i // 左半剩下的都比 a[j] 大
			tmp[k] = a[j]
			j++
		}
	}
	copy(a, tmp)
	return inv
}

// HackerRank 上只要實作這個函式
func countInversions(arr []int) int {
	return sortCount(arr, make([]int, len(arr)))
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, n int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, countInversions(readInts(in, n)))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
