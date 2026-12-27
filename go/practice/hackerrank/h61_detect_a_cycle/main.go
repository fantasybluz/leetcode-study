// 61. Linked Lists: Detect a Cycle(偵測鏈結串列中的環)（簡單）
// 題目：https://www.hackerrank.com/challenges/ctci-linked-list-cycle/problem
// 測試：go test ./practice/hackerrank/h61_detect_a_cycle

package main

import (
	"bufio"
	"fmt"
	"os"
)

type node struct {
	data int
	next *node
}

// HackerRank 上只要實作這個函式
func hasCycle(head *node) bool {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, pos int
	fmt.Fscan(in, &n)
	v := make([]*node, n)
	for i, x := range readInts(in, n) {
		v[i] = &node{data: x}
		if i > 0 {
			v[i-1].next = v[i]
		}
	}
	fmt.Fscan(in, &pos)
	var head *node
	if n > 0 {
		head = v[0]
		if pos >= 0 {
			v[n-1].next = v[pos] // 尾巴接回第 pos 個節點（從 0 算）形成環
		}
	}
	if hasCycle(head) { // Go 不能把 bool 直接轉成 0/1
		fmt.Fprintln(out, 1)
	} else {
		fmt.Fprintln(out, 0)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
