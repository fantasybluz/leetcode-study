package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// HackerRank 上只要實作這個函式
func repeatedString(s string, n int) int {
	full, rest := n/len(s), n%len(s)
	// 完整重複的部分，加上最後不完整那段的前 rest 個字元
	return full*strings.Count(s, "a") + strings.Count(s[:rest], "a")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s string
	var n int
	fmt.Fscan(in, &s, &n)
	fmt.Fprintln(out, repeatedString(s, n))
}
