package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func isBalanced(s string) string {
	match := map[byte]byte{')': '(', ']': '[', '}': '{'}
	st := []byte{}
	for i := 0; i < len(s); i++ {
		open, isClose := match[s[i]]
		if !isClose {
			st = append(st, s[i])
			continue
		}
		// 右括號：堆疊頂端必須是對應的左括號
		if len(st) == 0 || st[len(st)-1] != open {
			return "NO"
		}
		st = st[:len(st)-1]
	}
	if len(st) > 0 {
		return "NO"
	}
	return "YES"
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	var s string
	fmt.Fscan(in, &n)
	for ; n > 0; n-- {
		fmt.Fscan(in, &s)
		fmt.Fprintln(out, isBalanced(s))
	}
}
