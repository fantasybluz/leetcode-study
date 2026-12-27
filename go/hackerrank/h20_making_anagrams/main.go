package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func makeAnagram(a, b string) int {
	var cnt [26]int
	for _, c := range a {
		cnt[c-'a']++
	}
	for _, c := range b {
		cnt[c-'a']--
	}
	ans := 0
	for _, x := range cnt { // 多出來的都要刪
		if x < 0 {
			x = -x // Go 沒有整數版的 abs，math.Abs 只收 float64
		}
		ans += x
	}
	return ans
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var a, b string
	fmt.Fscan(in, &a, &b)
	fmt.Fprintln(out, makeAnagram(a, b))
}
