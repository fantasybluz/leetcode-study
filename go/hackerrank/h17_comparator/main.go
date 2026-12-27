package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type player struct {
	name  string
	score int
}

// HackerRank 這題要寫比較器；Go 的 less 回傳「a 是否要排在 b 前面」
func less(a, b player) bool {
	if a.score != b.score {
		return a.score > b.score // 分數高的在前
	}
	return a.name < b.name // 同分比名字字典序
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	players := make([]player, n)
	for i := range players {
		fmt.Fscan(in, &players[i].name, &players[i].score)
	}
	sort.Slice(players, func(i, j int) bool { return less(players[i], players[j]) })
	for _, p := range players {
		fmt.Fprintln(out, p.name, p.score)
	}
}
