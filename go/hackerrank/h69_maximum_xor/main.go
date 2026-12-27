package main

import (
	"bufio"
	"fmt"
	"os"
)

const bitLen = 31 // 值 <= 1e9 < 2^30，留 31 位元保險

// HackerRank 上只要實作這個函式
func maxXor(arr, queries []int) []int {
	// 二元字典樹（Trie）：child[node][bit]，0 代表沒有子節點
	child := make([][2]int, 1, len(arr)*bitLen+1)
	for _, x := range arr {
		cur := 0
		for b := bitLen - 1; b >= 0; b-- {
			bit := x >> b & 1
			if child[cur][bit] == 0 {
				child[cur][bit] = len(child)
				child = append(child, [2]int{})
			}
			cur = child[cur][bit]
		}
	}
	res := make([]int, len(queries))
	for i, q := range queries {
		cur := 0
		for b := bitLen - 1; b >= 0; b-- {
			want := q>>b&1 ^ 1 // 貪心：高位優先，盡量走相反的位元
			if child[cur][want] != 0 {
				res[i] |= 1 << b
			} else {
				want ^= 1
			}
			cur = child[cur][want]
		}
	}
	return res
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, m int
	fmt.Fscan(in, &n)
	arr := readInts(in, n)
	fmt.Fscan(in, &m)
	for _, x := range maxXor(arr, readInts(in, m)) {
		fmt.Fprintln(out, x)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
