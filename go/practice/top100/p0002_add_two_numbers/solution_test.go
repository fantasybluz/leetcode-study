package p0002

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Vals(addTwoNumbers(lc.List(2, 4, 3), lc.List(5, 6, 4))), []int{7, 0, 8})
	lc.Eq(t, "連續進位", lc.Vals(addTwoNumbers(lc.List(9, 9, 9, 9), lc.List(9, 9))), []int{8, 9, 0, 0, 1})
	lc.Eq(t, "零", lc.Vals(addTwoNumbers(lc.List(0), lc.List(0))), []int{0})
}
