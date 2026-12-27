package p0108

import (
	"slices"
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	for _, a := range [][]int{{-10, -3, 0, 5, 9}, {1, 3}, {1, 2, 3, 4, 5, 6, 7, 8}} {
		root := sortedArrayToBST(slices.Clone(a))
		lc.Eq(t, "中序等於原陣列", lc.Inorder(root), a)
		lc.Eq(t, "高度平衡", lc.Balanced(root), true)
	}
}
