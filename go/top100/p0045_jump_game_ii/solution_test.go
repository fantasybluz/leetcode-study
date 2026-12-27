package p0045

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", jump([]int{2, 3, 1, 1, 4}), 2)
	lc.Eq(t, "範例二", jump([]int{2, 3, 0, 1, 4}), 2)
	lc.Eq(t, "只有一格", jump([]int{0}), 0)
}
