package main

import (
	"bufio"
	"fmt"
	"os"
)

var memo = map[int]int{0: 0, 1: 1} // 終止條件：F(0)=0、F(1)=1

// HackerRank 上只要實作這個函式
func fibonacci(n int) int {
	if v, ok := memo[n]; ok { // 記憶化，避免指數級重算
		return v
	}
	memo[n] = fibonacci(n-1) + fibonacci(n-2)
	return memo[n]
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, fibonacci(n))
}
