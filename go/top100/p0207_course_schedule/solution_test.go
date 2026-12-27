package p0207

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "可以", canFinish(2, [][]int{{1, 0}}), true)
	lc.Eq(t, "有環", canFinish(2, [][]int{{1, 0}, {0, 1}}), false)
	lc.Eq(t, "菱形", canFinish(4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}), true)
}
