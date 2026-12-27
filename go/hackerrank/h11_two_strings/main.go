package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// HackerRank 上只要實作這個函式
func twoStrings(s1, s2 string) string {
	// 只要有一個共同字元，就有長度 1 的共同子字串
	if strings.ContainsAny(s1, s2) {
		return "YES"
	}
	return "NO"
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var p int
	var s1, s2 string
	fmt.Fscan(in, &p)
	for ; p > 0; p-- {
		fmt.Fscan(in, &s1, &s2)
		fmt.Fprintln(out, twoStrings(s1, s2))
	}
}
