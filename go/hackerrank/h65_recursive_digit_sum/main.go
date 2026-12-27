package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func superDigit(n string, k int) int {
	// 不要真的把 n 重複 k 次：先算 n 的位數和，再乘 k
	sum := 0
	for _, c := range n {
		sum += int(c - '0')
	}
	sum *= k
	for sum >= 10 { // 反覆取位數和直到剩一位
		t := 0
		for ; sum > 0; sum /= 10 {
			t += sum % 10
		}
		sum = t
	}
	return sum
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n string
	var k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, superDigit(n, k))
}
