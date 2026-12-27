package p0019

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Vals(removeNthFromEnd(lc.List(1, 2, 3, 4, 5), 2)), []int{1, 2, 3, 5})
	lc.Eq(t, "刪到空", lc.Vals(removeNthFromEnd(lc.List(1), 1)), []int{})
	lc.Eq(t, "刪第一個", lc.Vals(removeNthFromEnd(lc.List(1, 2), 2)), []int{2})
}
