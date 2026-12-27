package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minimumSwaps(arr []int) int {
	swaps := 0
	for i := range arr {
		// 把目前位置上的數字直接換到它該去的位置，直到位置 i 放對
		for arr[i] != i+1 {
			target := arr[i] - 1
			arr[i], arr[target] = arr[target], arr[i]
			swaps++
		}
	}
	return swaps
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, minimumSwaps(readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
