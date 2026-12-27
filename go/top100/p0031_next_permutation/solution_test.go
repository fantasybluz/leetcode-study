package p0031

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", lc.Mut([]int{1, 2, 3}, nextPermutation), []int{1, 3, 2})
	lc.Eq(t, "已是最大", lc.Mut([]int{3, 2, 1}, nextPermutation), []int{1, 2, 3})
	lc.Eq(t, "有重複", lc.Mut([]int{1, 5, 1}, nextPermutation), []int{5, 1, 1})
	lc.Eq(t, "中間轉折", lc.Mut([]int{1, 3, 2}, nextPermutation), []int{2, 1, 3})
}
