package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func substrCount(n int, s string) int {
	// 先做連續段壓縮：字元與長度
	type run struct {
		ch  byte
		cnt int
	}
	runs := []run{}
	for i := 0; i < n; i++ {
		if i > 0 && s[i] == s[i-1] {
			runs[len(runs)-1].cnt++
		} else {
			runs = append(runs, run{s[i], 1})
		}
	}
	ans := 0
	for k, r := range runs {
		// 第一種：全部相同字元的子字串
		ans += r.cnt * (r.cnt + 1) / 2
		// 第二種：中間一個不同字元、兩邊相同
		if r.cnt == 1 && k > 0 && k+1 < len(runs) && runs[k-1].ch == runs[k+1].ch {
			ans += min(runs[k-1].cnt, runs[k+1].cnt)
		}
	}
	return ans
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	var s string
	fmt.Fscan(in, &n, &s)
	fmt.Fprintln(out, substrCount(n, s))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
