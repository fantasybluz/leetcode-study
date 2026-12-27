package p0287

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", findDuplicate([]int{1, 3, 4, 2, 2}), 2)
	lc.Eq(t, "範例二", findDuplicate([]int{3, 1, 3, 4, 2}), 3)
	lc.Eq(t, "重複很多次", findDuplicate([]int{3, 3, 3, 3, 3}), 3)
}
