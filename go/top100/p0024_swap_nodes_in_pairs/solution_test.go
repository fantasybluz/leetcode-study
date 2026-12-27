package p0024

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "偶數個", lc.Vals(swapPairs(lc.List(1, 2, 3, 4))), []int{2, 1, 4, 3})
	lc.Eq(t, "奇數個", lc.Vals(swapPairs(lc.List(1, 2, 3))), []int{2, 1, 3})
	lc.Eq(t, "空串列", lc.Vals(swapPairs(nil)), []int{})
}
