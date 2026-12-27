// 52. Tree: Height of a Binary Tree(二元樹的高度)（簡單）
// 題目：https://www.hackerrank.com/challenges/tree-height-of-a-binary-tree/problem
// 測試：go test ./practice/hackerrank/h52_height_of_a_binary_tree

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

// 依題目的方式插入 BST：小於等於往左，大於往右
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
	panic("TODO: 在這裡寫你的解法")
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
