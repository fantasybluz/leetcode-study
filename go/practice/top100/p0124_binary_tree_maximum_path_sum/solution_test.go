package p0124

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", maxPathSum(lc.Tree(1, 2, 3)), 6)
	lc.Eq(t, "範例二", maxPathSum(lc.Tree(-10, 9, 20, nil, nil, 15, 7)), 42)
	lc.Eq(t, "單一負數", maxPathSum(lc.Tree(-3)), -3)
}
