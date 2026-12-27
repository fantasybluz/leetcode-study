package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func countingValleys(steps int, path string) int {
	level, valleys := 0, 0
	for _, c := range path {
		if c == 'U' {
			level++
			if level == 0 {
				valleys++ // 從海平面以下爬回 0，代表走完一個山谷
			}
		} else {
			level--
		}
	}
	return valleys
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var steps int
	var path string
	fmt.Fscan(in, &steps, &path)
	fmt.Fprintln(out, countingValleys(steps, path))
}
