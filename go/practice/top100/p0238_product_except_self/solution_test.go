package p0238

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", productExceptSelf([]int{1, 2, 3, 4}), []int{24, 12, 8, 6})
	lc.Eq(t, "一個零", productExceptSelf([]int{-1, 1, 0, -3, 3}), []int{0, 0, 9, 0, 0})
	lc.Eq(t, "兩個零", productExceptSelf([]int{0, 0, 2}), []int{0, 0, 0})
}
