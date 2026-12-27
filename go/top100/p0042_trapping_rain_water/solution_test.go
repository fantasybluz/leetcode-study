package p0042

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", trap([]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}), 6)
	lc.Eq(t, "範例二", trap([]int{4, 2, 0, 3, 2, 5}), 9)
	lc.Eq(t, "接不到水", trap([]int{1, 2, 3}), 0)
}
