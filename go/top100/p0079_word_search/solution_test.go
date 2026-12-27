package p0079

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	b := lc.Grid("ABCE", "SFCS", "ADEE")
	lc.Eq(t, "ABCCED", exist(b, "ABCCED"), true)
	lc.Eq(t, "SEE", exist(b, "SEE"), true)
	lc.Eq(t, "不能重複走", exist(b, "ABCB"), false)
}
