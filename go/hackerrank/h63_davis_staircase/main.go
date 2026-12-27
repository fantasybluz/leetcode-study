package main

import (
	"bufio"
	"fmt"
	"os"
)

const mod = 10000000007 // 10^10+7，超過 int32 範圍

// HackerRank 上只要實作這個函式
func stepPerms(n int) int {
	// a, b, c = ways[i-2], ways[i-1], ways[i]，ways[0] = 1
	a, b, c := 0, 0, 1
	for i := 1; i <= n; i++ {
		a, b, c = b, c, (a+b+c)%mod
	}
	return c
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s, n int
	fmt.Fscan(in, &s)
	for ; s > 0; s-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, stepPerms(n))
	}
}
