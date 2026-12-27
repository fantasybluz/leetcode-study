package p0098

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "合法", isValidBST(lc.Tree(2, 1, 3)), true)
	lc.Eq(t, "範例二", isValidBST(lc.Tree(5, 1, 4, nil, nil, 3, 6)), false)
	lc.Eq(t, "孫節點違規", isValidBST(lc.Tree(5, 4, 6, nil, nil, 3, 7)), false)
	lc.Eq(t, "相等不合法", isValidBST(lc.Tree(2, 2, 2)), false)
	lc.Eq(t, "32 位元極值", isValidBST(lc.Tree(2147483647)), true)
}
