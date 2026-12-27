package main

import (
	"bufio"
	"fmt"
	"os"
)

type node struct {
	data       int
	next, prev *node
}

// 由值建立雙向鏈結串列
func build(vals []int) *node {
	var head, tail *node
	for _, v := range vals {
		n := &node{data: v, prev: tail}
		if head == nil {
			head = n
		} else {
			tail.next = n
		}
		tail = n
	}
	return head
}

func values(head *node) []int {
	vals := []int{}
	for p := head; p != nil; p = p.next {
		vals = append(vals, p.data)
	}
	return vals
}

// HackerRank 上只要實作這個函式
func sortedInsert(head *node, data int) *node {
	n := &node{data: data}
	if head == nil { // 空串列
		return n
	}
	if data <= head.data { // 插在最前面
		n.next = head
		head.prev = n
		return n
	}
	cur := head
	for cur.next != nil && cur.next.data < data { // 停在最後一個比 data 小的節點
		cur = cur.next
	}
	n.next, n.prev = cur.next, cur
	if cur.next != nil { // 不是插在尾巴才要接 prev
		cur.next.prev = n
	}
	cur.next = n
	return head
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, n, data int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &n)
		head := build(readInts(in, n))
		fmt.Fscan(in, &data)
		printInts(out, values(sortedInsert(head, data)))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

// 印成一行，以空白分隔
func printInts(out *bufio.Writer, a []int) {
	for i, x := range a {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, x)
	}
	fmt.Fprintln(out)
}
