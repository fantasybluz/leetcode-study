package p0074

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	m := [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}
	lc.Eq(t, "找得到", searchMatrix(m, 3), true)
	lc.Eq(t, "找不到", searchMatrix(m, 13), false)
	lc.Eq(t, "最後一個", searchMatrix(m, 60), true)
}
