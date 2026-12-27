package p0141

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "有環", hasCycle(lc.Cycle(1, 3, 2, 0, -4)), true)
	lc.Eq(t, "自己指自己", hasCycle(lc.Cycle(0, 1)), true)
	lc.Eq(t, "無環", hasCycle(lc.List(1, 2)), false)
	lc.Eq(t, "空串列", hasCycle(nil), false)
}
