package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳字串）
func minimumBribes(q []int) string {
	bribes := 0
	for i := len(q) - 1; i >= 0; i-- {
		v := q[i]
		// 編號 v 原本站在 v-1（0-based），往前超過 2 格就不可能
		if v-(i+1) > 2 {
			return "Too chaotic"
		}
		// 能超車 v 的人，最前面只會到 v-2 這個位置
		for j := max(0, v-2); j < i; j++ {
			if q[j] > v {
				bribes++
			}
		}
	}
	return strconv.Itoa(bribes)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, n int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, minimumBribes(readInts(in, n)))
	}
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
