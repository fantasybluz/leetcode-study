package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func poisonousPlants(p []int) int {
	type plant struct{ val, days int }
	st := []plant{}
	ans := 0
	for _, x := range p {
		days := 0
		// 左邊農藥量 >= x 的植物得先死光
		for len(st) > 0 && st[len(st)-1].val >= x {
			days = max(days, st[len(st)-1].days)
			st = st[:len(st)-1]
		}
		if len(st) == 0 {
			days = 0 // 左邊沒有更小的，永遠不會死
		} else {
			days++
		}
		ans = max(ans, days)
		st = append(st, plant{x, days})
	}
	return ans
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, poisonousPlants(readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
