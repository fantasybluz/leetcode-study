package p0322

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", coinChange([]int{1, 2, 5}, 11), 3)
	lc.Eq(t, "湊不出來", coinChange([]int{2}, 3), -1)
	lc.Eq(t, "金額 0", coinChange([]int{1}, 0), 0)
	lc.Eq(t, "貪心會錯", coinChange([]int{1, 3, 4}, 6), 2)
}
