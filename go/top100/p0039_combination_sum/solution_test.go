package p0039

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqSet(t, "範例一", combinationSum([]int{2, 3, 6, 7}, 7), [][]int{{2, 2, 3}, {7}})
	lc.EqSet(t, "範例二", combinationSum([]int{2, 3, 5}, 8), [][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}})
	lc.EqSet(t, "無解", combinationSum([]int{2}, 1), [][]int{})
}
