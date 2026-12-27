package p0148

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", lc.Vals(sortList(lc.List(4, 2, 1, 3))), []int{1, 2, 3, 4})
	lc.Eq(t, "範例二", lc.Vals(sortList(lc.List(-1, 5, 3, 4, 0))), []int{-1, 0, 3, 4, 5})
	lc.Eq(t, "空串列", lc.Vals(sortList(nil)), []int{})
}
