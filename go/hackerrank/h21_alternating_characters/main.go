package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func alternatingCharacters(s string) int {
	del := 0
	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			del++ // 和前一個相同就刪掉
		}
	}
	return del
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	var s string
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &s)
		fmt.Fprintln(out, alternatingCharacters(s))
	}
}
