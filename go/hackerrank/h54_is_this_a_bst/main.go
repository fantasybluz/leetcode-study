package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

type node struct {
	data        int
	left, right *node
}

// 每個節點的值必須落在開區間 (lo, hi) 內
func check(n *node, lo, hi int) bool {
	if n == nil {
		return true
	}
	if n.data <= lo || n.data >= hi {
		return false
	}
	return check(n.left, lo, n.data) && check(n.right, n.data, hi)
}

// HackerRank 上只要實作這個函式
func checkBST(root *node) bool {
	return check(root, math.MinInt, math.MaxInt)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	a := readInts(in, n)
	// 陣列表示法：索引 i 的左右子節點在 2i+1、2i+2，-1 代表沒有節點
	var build func(i int) *node
	build = func(i int) *node {
		if i >= n || a[i] == -1 {
			return nil
		}
		return &node{a[i], build(2*i + 1), build(2*i + 2)}
	}
	if checkBST(build(0)) {
		fmt.Fprintln(out, "Yes")
	} else {
		fmt.Fprintln(out, "No")
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
