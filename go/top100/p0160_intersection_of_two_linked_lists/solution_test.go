package p0160

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	common := lc.List(8, 4, 5)
	a, b := lc.List(4, 1), lc.List(5, 6, 1)
	a.Next.Next, b.Next.Next.Next = common, common
	lc.Eq(t, "有交點", getIntersectionNode(a, b) == common, true)
	lc.Eq(t, "無交點", getIntersectionNode(lc.List(1, 2), lc.List(1)) == nil, true)
	lc.Eq(t, "同一條", getIntersectionNode(common, common) == common, true)
}
