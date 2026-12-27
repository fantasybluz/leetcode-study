package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳交換次數，由 main 印）
func countSwaps(a []int) int {
	swaps := 0
	for range a {
		for j := 0; j < len(a)-1; j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
				swaps++
			}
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
	a := readInts(in, n)
	fmt.Fprintf(out, "Array is sorted in %d swaps.\n", countSwaps(a))
	fmt.Fprintln(out, "First Element:", a[0]) // Println 會自動在參數之間補空白
	fmt.Fprintln(out, "Last Element:", a[n-1])
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
