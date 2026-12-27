// 57. Insert a node at a specific position in a linked list(在鏈結串列指定位置插入節點)（簡單）
// 題目：https://www.hackerrank.com/challenges/insert-a-node-at-a-specific-position-in-a-linked-list/problem
// 測試：go test ./practice/hackerrank/h57_insert_node_at_position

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
func insertNodeAtPosition(head *node, data, position int) *node {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, data, position int
	fmt.Fscan(in, &n)
	head := build(readInts(in, n))
	fmt.Fscan(in, &data, &position)
	vals := []int{}
	for p := insertNodeAtPosition(head, data, position); p != nil; p = p.next {
		vals = append(vals, p.data)
	}
	printInts(out, vals)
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
