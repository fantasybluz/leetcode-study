package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func commonChild(s1, s2 string) int {
	// 只保留上一列和目前這一列，空間 O(m)
	prev, cur := make([]int, len(s2)+1), make([]int, len(s2)+1)
	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ {
			if s1[i-1] == s2[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev, cur = cur, prev // 交換 slice 只是交換指標，不會複製內容
	}
	return prev[len(s2)]
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s1, s2 string
	fmt.Fscan(in, &s1, &s2)
	fmt.Fprintln(out, commonChild(s1, s2))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
