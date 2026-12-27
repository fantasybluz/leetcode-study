package p0053

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", maxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}), 6)
	lc.Eq(t, "全負", maxSubArray([]int{-3, -1, -2}), -1)
	lc.Eq(t, "全部都要", maxSubArray([]int{5, 4, -1, 7, 8}), 23)
}
