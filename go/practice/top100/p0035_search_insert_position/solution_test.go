package p0035

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	a := []int{1, 3, 5, 6}
	lc.Eq(t, "找到", searchInsert(a, 5), 2)
	lc.Eq(t, "插中間", searchInsert(a, 2), 1)
	lc.Eq(t, "插最後", searchInsert(a, 7), 4)
	lc.Eq(t, "插最前", searchInsert(a, 0), 0)
}
