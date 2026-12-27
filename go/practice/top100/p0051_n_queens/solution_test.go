package p0051

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqAnyOrder(t, "n=4", solveNQueens(4), [][]string{{".Q..", "...Q", "Q...", "..Q."}, {"..Q.", "Q...", "...Q", ".Q.."}})
	lc.EqAnyOrder(t, "n=1", solveNQueens(1), [][]string{{"Q"}})
	lc.Eq(t, "n=8 個數", len(solveNQueens(8)), 92)
}
