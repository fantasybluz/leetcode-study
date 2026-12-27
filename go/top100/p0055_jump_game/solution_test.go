package p0055

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "可以", canJump([]int{2, 3, 1, 1, 4}), true)
	lc.Eq(t, "卡在 0", canJump([]int{3, 2, 1, 0, 4}), false)
	lc.Eq(t, "只有一格", canJump([]int{0}), true)
}
