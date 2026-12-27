package p0226

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Level(invertTree(lc.Tree(4, 2, 7, 1, 3, 6, 9))), lc.Level(lc.Tree(4, 7, 2, 9, 6, 3, 1)))
	lc.Eq(t, "只有左子", lc.Level(invertTree(lc.Tree(1, 2))), lc.Level(lc.Tree(1, nil, 2)))
	lc.Eq(t, "空樹", invertTree(nil) == nil, true)
}
