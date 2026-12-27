package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func luckBalance(k int, contests [][]int) int {
	total := 0
	important := []int{}
	for _, c := range contests {
		if c[1] == 0 {
			total += c[0] // 不重要的比賽全部輸掉
		} else {
			important = append(important, c[0])
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(important)))
	for i, luck := range important {
		if i < k {
			total += luck // 運氣最大的 k 場輸掉
		} else {
			total -= luck // 其餘必須贏
		}
	}
	return total
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	contests := make([][]int, n)
	for i := range contests {
		contests[i] = readInts(in, 2)
	}
	fmt.Fprintln(out, luckBalance(k, contests))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
