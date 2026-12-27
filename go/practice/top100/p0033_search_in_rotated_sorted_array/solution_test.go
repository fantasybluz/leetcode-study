package p0033

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	a := []int{4, 5, 6, 7, 0, 1, 2}
	for i, x := range a {
		lc.Eq(t, "每個元素都找得到", search(a, x), i)
	}
	lc.Eq(t, "找不到", search(a, 3), -1)
	lc.Eq(t, "兩個元素", search([]int{3, 1}, 1), 1)
}
