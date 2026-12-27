package p0034

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", searchRange([]int{5, 7, 7, 8, 8, 10}, 8), []int{3, 4})
	lc.Eq(t, "找不到", searchRange([]int{5, 7, 7, 8, 8, 10}, 6), []int{-1, -1})
	lc.Eq(t, "空陣列", searchRange([]int{}, 0), []int{-1, -1})
	lc.Eq(t, "全部都是", searchRange([]int{2, 2, 2}, 2), []int{0, 2})
}
