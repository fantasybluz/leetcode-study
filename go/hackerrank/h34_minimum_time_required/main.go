package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minTime(machines []int, goal int) int {
	fastest := machines[0]
	for _, m := range machines {
		fastest = min(fastest, m)
	}
	lo, hi := 1, fastest*goal // 最快那台獨力完成的天數
	for lo < hi {
		mid := lo + (hi-lo)/2
		made := 0
		for _, m := range machines {
			made += mid / m
			if made >= goal {
				break // 提早停，也避免加總溢位
			}
		}
		if made >= goal {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, goal int
	fmt.Fscan(in, &n, &goal)
	fmt.Fprintln(out, minTime(readInts(in, n), goal))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
