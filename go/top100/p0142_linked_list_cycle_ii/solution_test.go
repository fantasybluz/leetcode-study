package p0142

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	h := lc.Cycle(1, 3, 2, 0, -4)
	lc.Eq(t, "入環點在第二個", detectCycle(h) == h.Next, true)
	h = lc.Cycle(0, 1, 2)
	lc.Eq(t, "入環點是頭", detectCycle(h) == h, true)
	lc.Eq(t, "無環", detectCycle(lc.List(1, 2)) == nil, true)
}
