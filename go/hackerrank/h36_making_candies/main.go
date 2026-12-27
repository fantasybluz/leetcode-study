package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func ceilDiv(a, b int) int { return (a + b - 1) / b }

// 每回合產量 m*w，超過 limit 就直接當成 limit，避免 64 位元溢位
func production(m, w, limit int) int {
	if m >= ceilDiv(limit, w) { // 用除法判斷 m*w >= limit，不先相乘
		return limit
	}
	return m * w
}

// HackerRank 上只要實作這個函式
func minimumPasses(m, w, p, n int) int {
	passes, candy := 0, 0
	best := math.MaxInt
	for {
		prod := production(m, w, n)
		// 選項一：從現在起不再投資，一直等到湊滿 n
		best = min(best, passes+ceilDiv(n-candy, prod))
		if prod == n {
			break // 再一回合就達標，不可能更好
		}
		if candy < p {
			// 買不起：先等到夠買一個（一次跳過多回合）
			step := ceilDiv(p-candy, prod)
			passes += step
			candy += step * prod
			if passes >= best {
				break
			}
			if candy >= n {
				best = passes
				break
			}
		}
		// 選項二：能買多少買多少，並平均分給 m 和 w（乘積最大）
		buy := candy / p
		candy %= p
		if m > w {
			m, w = w, m // 讓 m 是較小的一方
		}
		if diff := w - m; buy <= diff {
			m += buy
		} else {
			rest := buy - diff
			m, w = w+rest/2, w+rest-rest/2
		}
		passes++
		candy += production(m, w, n)
		if candy >= n {
			best = min(best, passes)
			break
		}
		if passes >= best {
			break
		}
	}
	return best
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var m, w, p, n int
	fmt.Fscan(in, &m, &w, &p, &n)
	fmt.Fprintln(out, minimumPasses(m, w, p, n))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
