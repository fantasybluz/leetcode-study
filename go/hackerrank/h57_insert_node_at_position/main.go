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
	if position == 0 { // 插在最前面，頭節點會換人
		return &node{data, head}
	}
	cur := head
	for i := 0; i < position-1; i++ { // 走到插入點的前一個節點
		cur = cur.next
	}
	cur.next = &node{data, cur.next}
	return head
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
