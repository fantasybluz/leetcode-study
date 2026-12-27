package p0543

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", diameterOfBinaryTree(lc.Tree(1, 2, 3, 4, 5)), 3)
	lc.Eq(t, "只有根", diameterOfBinaryTree(lc.Tree(1)), 0)
	lc.Eq(t, "不經過根", diameterOfBinaryTree(lc.Tree(1, 2, nil, 3, 4, 5, nil, nil, 6)), 4)
}
