package p0200

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "一座島", numIslands(lc.Grid("11110", "11010", "11000", "00000")), 1)
	lc.Eq(t, "三座島", numIslands(lc.Grid("11000", "11000", "00100", "00011")), 3)
	lc.Eq(t, "全是水", numIslands(lc.Grid("0")), 0)
}
