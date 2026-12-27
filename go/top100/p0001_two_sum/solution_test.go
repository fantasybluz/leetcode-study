package p0001

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", twoSum([]int{2, 7, 11, 15}, 9), []int{0, 1})
	lc.Eq(t, "不能用到自己", twoSum([]int{3, 2, 4}, 6), []int{1, 2})
	lc.Eq(t, "重複值", twoSum([]int{3, 3}, 6), []int{0, 1})
	lc.Eq(t, "負數", twoSum([]int{-1, -2, -3, -4, -5}, -8), []int{2, 4})
}
