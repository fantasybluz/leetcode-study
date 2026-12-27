package p0073

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", lc.Mut([][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}, setZeroes), [][]int{{1, 0, 1}, {0, 0, 0}, {1, 0, 1}})
	lc.Eq(t, "範例二", lc.Mut([][]int{{0, 1, 2, 0}, {3, 4, 5, 2}, {1, 3, 1, 5}}, setZeroes), [][]int{{0, 0, 0, 0}, {0, 4, 5, 0}, {0, 3, 1, 0}})
	lc.Eq(t, "只有第一列", lc.Mut([][]int{{1, 0}, {1, 1}}, setZeroes), [][]int{{0, 0}, {1, 0}})
}
