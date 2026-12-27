package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳字串）
func checkMagazine(magazine, note []string) string {
	cnt := make(map[string]int)
	for _, w := range magazine {
		cnt[w]++
	}
	for _, w := range note {
		if cnt[w] == 0 {
			return "No"
		}
		cnt[w]-- // 每個字只能用一次，用完就扣
	}
	return "Yes"
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var m, n int
	fmt.Fscan(in, &m, &n)
	magazine, note := make([]string, m), make([]string, n)
	for i := range magazine {
		fmt.Fscan(in, &magazine[i])
	}
	for i := range note {
		fmt.Fscan(in, &note[i])
	}
	fmt.Fprintln(out, checkMagazine(magazine, note))
}
