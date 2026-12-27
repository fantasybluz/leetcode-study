package p0206

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Vals(reverseList(lc.List(1, 2, 3, 4, 5))), []int{5, 4, 3, 2, 1})
	lc.Eq(t, "空串列", lc.Vals(reverseList(nil)), []int{})
}
