package p0199

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", rightSideView(lc.Tree(1, 2, 3, nil, 5, nil, 4)), []int{1, 3, 4})
	lc.Eq(t, "左邊比較深", rightSideView(lc.Tree(1, 2, 3, 4)), []int{1, 3, 4})
	lc.Eq(t, "空樹", rightSideView(nil), []int{})
}
