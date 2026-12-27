package p0023

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Vals(mergeKLists([]*ListNode{lc.List(1, 4, 5), lc.List(1, 3, 4), lc.List(2, 6)})), []int{1, 1, 2, 3, 4, 4, 5, 6})
	lc.Eq(t, "沒有串列", lc.Vals(mergeKLists(nil)), []int{})
	lc.Eq(t, "含空串列", lc.Vals(mergeKLists([]*ListNode{nil, lc.List(1)})), []int{1})
}
