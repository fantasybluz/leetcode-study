// 30. Hash Tables: Ice Cream Parlor(雜湊表：冰淇淋店)（中等）
// 題目：https://www.hackerrank.com/challenges/ctci-ice-cream-parlor/problem
// 測試：go test ./practice/hackerrank/h30_ice_cream_parlor

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳兩個編號）
func whatFlavors(cost []int, money int) (int, int) {
	panic("TODO: 在這裡寫你的解法")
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
