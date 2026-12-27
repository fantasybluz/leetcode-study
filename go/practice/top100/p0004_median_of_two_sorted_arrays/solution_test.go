package p0004

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "奇數個", findMedianSortedArrays([]int{1, 3}, []int{2}), 2.0)
	lc.Eq(t, "偶數個", findMedianSortedArrays([]int{1, 2}, []int{3, 4}), 2.5)
	lc.Eq(t, "一邊空", findMedianSortedArrays([]int{}, []int{1}), 1.0)
	lc.Eq(t, "完全分開", findMedianSortedArrays([]int{7, 8, 9}, []int{1, 2, 3, 4, 5}), 4.5)
}
