package p0230

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", kthSmallest(lc.Tree(3, 1, 4, nil, 2), 1), 1)
	lc.Eq(t, "範例二", kthSmallest(lc.Tree(5, 3, 6, 2, 4, nil, nil, 1), 3), 3)
	lc.Eq(t, "最後一個", kthSmallest(lc.Tree(2, 1, 3), 3), 3)
}
