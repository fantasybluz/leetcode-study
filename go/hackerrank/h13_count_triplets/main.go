package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func countTriplets(arr []int, r int) int {
	single, pairs := make(map[int]int), make(map[int]int) // 以 x 結尾的長度 1、長度 2 等比序列數
	ans := 0
	for _, x := range arr {
		if x%r == 0 {
			prev := x / r
			// 順序很重要：先用舊的 pairs 結算三元組，再更新，r = 1 時才不會自己配自己
			ans += pairs[prev]
			pairs[x] += single[prev]
		}
		single[x]++
	}
	return ans
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, r int
	fmt.Fscan(in, &n, &r)
	fmt.Fprintln(out, countTriplets(readInts(in, n), r))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
