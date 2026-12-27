package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func reverseShuffleMerge(s string) string {
	var need, remain [26]int
	for _, c := range s {
		remain[c-'a']++
	}
	for i := range need {
		need[i] = remain[i] / 2 // A 裡每個字母的數量
	}
	st := []byte{}
	// A 是 reverse(s) 的子序列，所以從尾巴往前掃
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i] - 'a'
		remain[c]-- // remain 只算「還沒掃到」的部分
		if need[c] == 0 {
			continue // 這個字母已經湊滿
		}
		// 堆疊頂比較大，而且後面還夠補回來，就把它彈出
		for len(st) > 0 {
			top := st[len(st)-1] - 'a'
			if top <= c || remain[top] <= need[top] {
				break
			}
			need[top]++
			st = st[:len(st)-1]
		}
		st = append(st, s[i])
		need[c]--
	}
	return string(st)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s string
	fmt.Fscan(in, &s)
	fmt.Fprintln(out, reverseShuffleMerge(s))
}
