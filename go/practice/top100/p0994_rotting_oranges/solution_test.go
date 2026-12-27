package p0994

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", orangesRotting([][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}), 4)
	lc.Eq(t, "爛不到", orangesRotting([][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}), -1)
	lc.Eq(t, "沒有新鮮的", orangesRotting([][]int{{0, 2}}), 0)
}
