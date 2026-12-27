package main

import (
	"bufio"
	"fmt"
	"os"
)

type node struct {
	data        int
	left, right *node
}

// 依 HackerRank 的方式插入 BST：小於等於往左，大於往右
func insert(root *node, data int) *node {
	if root == nil {
		return &node{data: data}
	}
	if data <= root.data {
		root.left = insert(root.left, data)
	} else {
		root.right = insert(root.right, data)
	}
	return root
}

// HackerRank 上只要實作這個函式
func lca(root *node, v1, v2 int) *node {
	cur := root
	for cur != nil {
		switch {
		case v1 < cur.data && v2 < cur.data: // 兩個都在左邊
			cur = cur.left
		case v1 > cur.data && v2 > cur.data: // 兩個都在右邊
			cur = cur.right
		default:
			return cur // 分岔點（或其中一個就是自己）
		}
	}
	return nil
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, v1, v2 int
	fmt.Fscan(in, &n)
	var root *node
	for _, x := range readInts(in, n) {
		root = insert(root, x)
	}
	fmt.Fscan(in, &v1, &v2)
	fmt.Fprintln(out, lca(root, v1, v2).data)
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
