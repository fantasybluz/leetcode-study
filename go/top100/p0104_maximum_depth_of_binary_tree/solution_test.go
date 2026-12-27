package p0104

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", maxDepth(lc.Tree(3, 9, 20, nil, nil, 15, 7)), 3)
	lc.Eq(t, "空樹", maxDepth(nil), 0)
	lc.Eq(t, "歪斜", maxDepth(lc.Tree(1, nil, 2)), 2)
}
