// 60. Find Merge Point of Two Lists(找出兩條串列的合併點)（簡單）
// 題目：https://www.hackerrank.com/challenges/find-the-merge-point-of-two-joined-linked-lists/problem
// 測試：go test ./practice/hackerrank/h60_find_merge_point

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

// 由值建立單向鏈結串列
func build(vals []int) *node {
	dummy := &node{}
	tail := dummy
	for _, v := range vals {
		tail.next = &node{data: v}
		tail = tail.next
	}
	return dummy.next
}

// HackerRank 上只要實作這個函式
func findMergeNode(head1, head2 *node) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, index, n int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &index, &n)
		l1 := build(readInts(in, n))
		fmt.Fscan(in, &n)
		l2 := build(readInts(in, n))
		merge := l1
		for ; index > 0; index-- {
			merge = merge.next
		}
		tail := l2
		for tail.next != nil {
			tail = tail.next
		}
		tail.next = merge // 串列 2 的尾巴接到串列 1 第 index 個節點（從 0 算）
		fmt.Fprintln(out, findMergeNode(l1, l2))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
