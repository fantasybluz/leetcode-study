package p0236

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	r := lc.Tree(3, 5, 1, 6, 2, 0, 8, nil, nil, 7, 4)
	lc.Eq(t, "分在兩邊", lowestCommonAncestor(r, r.Left, r.Right).Val, 3)
	lc.Eq(t, "自己是祖先", lowestCommonAncestor(r, r.Left, r.Left.Right.Right).Val, 5)
	lc.Eq(t, "深處", lowestCommonAncestor(r, r.Left.Right.Left, r.Left.Right.Right).Val, 2)
}
