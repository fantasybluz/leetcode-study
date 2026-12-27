package p0121

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", maxProfit([]int{7, 1, 5, 3, 6, 4}), 5)
	lc.Eq(t, "一路跌", maxProfit([]int{7, 6, 4, 3, 1}), 0)
	lc.Eq(t, "最低點在後面", maxProfit([]int{2, 9, 1, 3}), 7)
}
