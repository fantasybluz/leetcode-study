package p0046

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqAnyOrder(t, "範例", permute([]int{1, 2, 3}), [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}})
	lc.EqAnyOrder(t, "一個數", permute([]int{1}), [][]int{{1}})
	lc.Eq(t, "5! 個", len(permute([]int{1, 2, 3, 4, 5})), 120)
}
