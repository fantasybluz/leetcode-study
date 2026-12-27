package p0437

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", pathSum(lc.Tree(10, 5, -3, 3, 2, nil, 11, 3, -2, nil, 1), 8), 3)
	lc.Eq(t, "範例二", pathSum(lc.Tree(5, 4, 8, 11, nil, 13, 4, 7, 2, nil, nil, 5, 1), 22), 3)
	lc.Eq(t, "不能跨分支", pathSum(lc.Tree(0, 1, 1), 1), 4)
	lc.Eq(t, "空樹", pathSum(nil, 0), 0)
}
