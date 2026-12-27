// 58. Inserting a Node Into a Sorted Doubly Linked List(在排序好的雙向鏈結串列插入節點)（簡單）
// 題目：https://www.hackerrank.com/challenges/insert-a-node-into-a-sorted-doubly-linked-list/problem
// 測試：go test ./practice/hackerrank/h58_sorted_insert_doubly_linked_list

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
	panic("TODO: 在這裡寫你的解法")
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
