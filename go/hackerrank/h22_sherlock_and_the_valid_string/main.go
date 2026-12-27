package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func isValid(s string) string {
	var cnt [26]int
	for _, c := range s {
		cnt[c-'a']++
	}
	freq := make(map[int]int) // 出現次數 -> 有幾種字母是這個次數
	lo, hi := len(s), 0       // 最小、最大的出現次數
	for _, x := range cnt {
		if x > 0 {
			freq[x]++
			lo, hi = min(lo, x), max(hi, x)
		}
	}
	switch {
	case len(freq) == 1:
		return "YES"
	case len(freq) > 2:
		return "NO"
	case lo == 1 && freq[lo] == 1: // 情況一：某個字母只出現 1 次，整個刪掉
		return "YES"
	case hi == lo+1 && freq[hi] == 1: // 情況二：只有一個字母多出現 1 次，刪掉它一個
		return "YES"
	}
	return "NO"
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s string
	fmt.Fscan(in, &s)
	fmt.Fprintln(out, isValid(s))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
