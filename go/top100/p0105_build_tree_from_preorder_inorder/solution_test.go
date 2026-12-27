package p0105

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Level(buildTree([]int{3, 9, 20, 15, 7}, []int{9, 3, 15, 20, 7})), lc.Level(lc.Tree(3, 9, 20, nil, nil, 15, 7)))
	lc.Eq(t, "單一節點", lc.Level(buildTree([]int{-1}, []int{-1})), lc.Level(lc.Tree(-1)))
	lc.Eq(t, "全左", lc.Level(buildTree([]int{3, 2, 1}, []int{1, 2, 3})), lc.Level(lc.Tree(3, 2, nil, 1)))
}
