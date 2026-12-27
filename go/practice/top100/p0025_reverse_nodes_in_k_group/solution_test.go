package p0025

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "k=2", lc.Vals(reverseKGroup(lc.List(1, 2, 3, 4, 5), 2)), []int{2, 1, 4, 3, 5})
	lc.Eq(t, "k=3", lc.Vals(reverseKGroup(lc.List(1, 2, 3, 4, 5), 3)), []int{3, 2, 1, 4, 5})
	lc.Eq(t, "k=1", lc.Vals(reverseKGroup(lc.List(1, 2), 1)), []int{1, 2})
}
