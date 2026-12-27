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
func reverse(head *node) *node {
	newHead := head
	for cur := head; cur != nil; cur = cur.prev { // 對調後，原本的 next 在 prev
		cur.next, cur.prev = cur.prev, cur.next // 每個節點把 next/prev 對調
		newHead = cur                           // 最後一個處理到的節點就是新的頭
	}
	return newHead
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, n int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &n)
		printInts(out, values(reverse(build(readInts(in, n)))))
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
