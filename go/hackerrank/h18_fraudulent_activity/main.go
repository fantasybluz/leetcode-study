package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func activityNotifications(expenditure []int, d int) int {
	var cnt [201]int // 金額範圍 0～200，用計數排序維護視窗
	for _, x := range expenditure[:d] {
		cnt[x]++
	}
	// 在計數陣列中找第 k 小（1-based）的值
	kth := func(k int) int {
		acc := 0
		for v, c := range cnt {
			acc += c
			if acc >= k {
				return v
			}
		}
		return -1
	}
	notices := 0
	for i := d; i < len(expenditure); i++ {
		// 用「中位數的兩倍」比較，避免偶數視窗出現小數；奇數時兩個 k 相同
		twiceMedian := kth((d+1)/2) + kth(d/2+1)
		if expenditure[i] >= twiceMedian {
			notices++
		}
		cnt[expenditure[i-d]]-- // 視窗往右滑一格
		cnt[expenditure[i]]++
	}
	return notices
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, d int
	fmt.Fscan(in, &n, &d)
	fmt.Fprintln(out, activityNotifications(readInts(in, n), d))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
