package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func riddle(arr []int) []int {
	n := len(arr)
	left, right := make([]int, n), make([]int, n) // 左右第一個比自己小（或相等）的位置
	st := []int{}
	for i, x := range arr {
		right[i] = n
		for len(st) > 0 && arr[st[len(st)-1]] >= x {
			right[st[len(st)-1]] = i // 被彈出時，右邊界就是 i
			st = st[:len(st)-1]
		}
		left[i] = -1
		if len(st) > 0 {
			left[i] = st[len(st)-1]
		}
		st = append(st, i)
	}
	ans := make([]int, n+1)
	for i, x := range arr {
		length := right[i] - left[i] - 1
		ans[length] = max(ans[length], x) // 題目的值都 >= 0，零值當初始值即可
	}
	// 長度 w 的答案至少是長度 w+1 的答案
	for w := n - 1; w >= 1; w-- {
		ans[w] = max(ans[w], ans[w+1])
	}
	return ans[1:]
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	printInts(out, riddle(readInts(in, n)))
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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
