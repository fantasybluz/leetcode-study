package p0153

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", findMin([]int{3, 4, 5, 1, 2}), 1)
	lc.Eq(t, "範例二", findMin([]int{4, 5, 6, 7, 0, 1, 2}), 0)
	lc.Eq(t, "沒有旋轉", findMin([]int{11, 13, 15, 17}), 11)
	lc.Eq(t, "兩個元素", findMin([]int{2, 1}), 1)
}
