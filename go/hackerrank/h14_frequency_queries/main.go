package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func freqQuery(queries [][]int) []int {
	cnt := make(map[int]int)     // 數值 -> 出現次數
	freqCnt := make(map[int]int) // 出現次數 -> 有幾個數值是這個次數
	res := []int{}
	for _, q := range queries {
		op, v := q[0], q[1]
		switch op {
		case 1:
			freqCnt[cnt[v]]--
			cnt[v]++
			freqCnt[cnt[v]]++
		case 2:
			if cnt[v] > 0 { // 不存在就什麼都不做
				freqCnt[cnt[v]]--
				cnt[v]--
				freqCnt[cnt[v]]++
			}
		default:
			if freqCnt[v] > 0 {
				res = append(res, 1)
			} else {
				res = append(res, 0)
			}
		}
	}
	return res
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	fmt.Fscan(in, &q)
	queries := make([][]int, q)
	for i := range queries {
		queries[i] = readInts(in, 2)
	}
	for _, x := range freqQuery(queries) {
		fmt.Fprintln(out, x)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
