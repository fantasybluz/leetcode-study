package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func sherlockAndAnagrams(s string) int {
	sig := make(map[[26]int]int) // 子字串的字母計數 -> 出現次數；陣列可以直接當 key
	pairs := 0
	for i := range s {
		var c [26]int
		for j := i; j < len(s); j++ {
			c[s[j]-'a']++
			pairs += sig[c] // 和前面每一個同簽章的子字串各配一對
			sig[c]++
		}
	}
	return pairs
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
		fmt.Fprintln(out, sherlockAndAnagrams(s))
	}
}
