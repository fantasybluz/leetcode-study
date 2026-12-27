package p0283

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Mut([]int{0, 1, 0, 3, 12}, moveZeroes), []int{1, 3, 12, 0, 0})
	lc.Eq(t, "單一零", lc.Mut([]int{0}, moveZeroes), []int{0})
	lc.Eq(t, "沒有零", lc.Mut([]int{1, 2}, moveZeroes), []int{1, 2})
}
