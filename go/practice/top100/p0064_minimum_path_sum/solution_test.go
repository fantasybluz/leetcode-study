package p0064

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", minPathSum([][]int{{1, 3, 1}, {1, 5, 1}, {4, 2, 1}}), 7)
	lc.Eq(t, "範例二", minPathSum([][]int{{1, 2, 3}, {4, 5, 6}}), 12)
	lc.Eq(t, "一格", minPathSum([][]int{{5}}), 5)
}
