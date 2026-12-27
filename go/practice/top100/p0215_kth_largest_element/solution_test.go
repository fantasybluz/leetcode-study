package p0215

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", findKthLargest([]int{3, 2, 1, 5, 6, 4}, 2), 5)
	lc.Eq(t, "有重複", findKthLargest([]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4), 4)
	lc.Eq(t, "單一元素", findKthLargest([]int{1}, 1), 1)
}
