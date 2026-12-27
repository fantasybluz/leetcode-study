package p0048

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "3x3", lc.Mut([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, rotate), [][]int{{7, 4, 1}, {8, 5, 2}, {9, 6, 3}})
	lc.Eq(t, "2x2", lc.Mut([][]int{{1, 2}, {3, 4}}, rotate), [][]int{{3, 1}, {4, 2}})
	lc.Eq(t, "1x1", lc.Mut([][]int{{1}}, rotate), [][]int{{1}})
}
