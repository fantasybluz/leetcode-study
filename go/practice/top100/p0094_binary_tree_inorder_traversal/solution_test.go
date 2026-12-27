package p0094

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", inorderTraversal(lc.Tree(1, nil, 2, 3)), []int{1, 3, 2})
	lc.Eq(t, "空樹", inorderTraversal(nil), []int{})
	lc.Eq(t, "BST", inorderTraversal(lc.Tree(4, 2, 6, 1, 3, 5, 7)), []int{1, 2, 3, 4, 5, 6, 7})
}
