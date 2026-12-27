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
	// 兩個指標走完自己的串列就換到對方的頭，走過的總長度相同，必定在合併點相遇
	a, b := head1, head2
	for a != b { // 比的是指標，不是值
		if a = a.next; a == nil {
			a = head2
		}
		if b = b.next; b == nil {
			b = head1
		}
	}
	return a.data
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
