package p0021

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Vals(mergeTwoLists(lc.List(1, 2, 4), lc.List(1, 3, 4))), []int{1, 1, 2, 3, 4, 4})
	lc.Eq(t, "都空", lc.Vals(mergeTwoLists(nil, nil)), []int{})
	lc.Eq(t, "一邊空", lc.Vals(mergeTwoLists(nil, lc.List(0))), []int{0})
}
