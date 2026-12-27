package p0102

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", levelOrder(lc.Tree(3, 9, 20, nil, nil, 15, 7)), [][]int{{3}, {9, 20}, {15, 7}})
	lc.Eq(t, "空樹", levelOrder(nil), [][]int{})
}
