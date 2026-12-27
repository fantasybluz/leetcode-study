package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func sockMerchant(n int, ar []int) int {
	cnt := make(map[int]int)
	for _, x := range ar {
		cnt[x]++
	}
	pairs := 0
	for _, c := range cnt {
		pairs += c / 2 // 每種顏色能湊幾雙
	}
	return pairs
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, sockMerchant(n, readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
