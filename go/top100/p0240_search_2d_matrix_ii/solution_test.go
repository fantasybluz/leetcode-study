package p0240

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	m := [][]int{{1, 4, 7, 11, 15}, {2, 5, 8, 12, 19}, {3, 6, 9, 16, 22}, {10, 13, 14, 17, 24}, {18, 21, 23, 26, 30}}
	lc.Eq(t, "找得到", searchMatrix(m, 5), true)
	lc.Eq(t, "找不到", searchMatrix(m, 20), false)
	lc.Eq(t, "左下角", searchMatrix(m, 18), true)
}
