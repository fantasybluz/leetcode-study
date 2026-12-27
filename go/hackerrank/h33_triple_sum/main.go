package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// 排序並去除重複值
func uniqSorted(v []int) []int {
	sort.Ints(v)
	res := v[:0] // 共用底層陣列，原地覆寫
	for i, x := range v {
		if i == 0 || x != res[len(res)-1] {
			res = append(res, x)
		}
	}
	return res
}

// HackerRank 上只要實作這個函式
func triplets(a, b, c []int) int {
	a, b, c = uniqSorted(a), uniqSorted(b), uniqSorted(c)
	ans, i, k := 0, 0, 0
	// b 由小到大，a、c 的指標只會往前走
	for _, q := range b {
		for i < len(a) && a[i] <= q {
			i++
		}
		for k < len(c) && c[k] <= q {
			k++
		}
		ans += i * k // 小於等於 q 的 p 個數 x r 個數
	}
	return ans
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var la, lb, lc int
	fmt.Fscan(in, &la, &lb, &lc)
	a, b, c := readInts(in, la), readInts(in, lb), readInts(in, lc)
	fmt.Fprintln(out, triplets(a, b, c))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
