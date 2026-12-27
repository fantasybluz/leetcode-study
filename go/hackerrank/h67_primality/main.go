package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func primality(n int) string {
	if n < 2 {
		return "Not prime" // 1 不是質數
	}
	// 只要試到 sqrt(n)
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return "Not prime"
		}
	}
	return "Prime"
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var p, n int
	fmt.Fscan(in, &p)
	for ; p > 0; p-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, primality(n))
	}
}
