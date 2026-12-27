package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func rotLeft(a []int, d int) []int {
	res := make([]int, 0, len(a))
	res = append(res, a[d:]...) // 從 d 開始的後半段先放
	return append(res, a[:d]...)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, d int
	fmt.Fscan(in, &n, &d)
	printInts(out, rotLeft(readInts(in, n), d))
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
