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
func height(root *node) int {
	if root == nil {
		return -1 // 空樹 -1，這樣葉節點會是 0（以邊數計）
	}
	return 1 + max(height(root.left), height(root.right))
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	var root *node
	for _, x := range readInts(in, n) {
		root = insert(root, x)
	}
	fmt.Fprintln(out, height(root))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
