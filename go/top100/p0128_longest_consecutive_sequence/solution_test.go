package p0128

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", longestConsecutive([]int{100, 4, 200, 1, 3, 2}), 4)
	lc.Eq(t, "有重複", longestConsecutive([]int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}), 9)
	lc.Eq(t, "空陣列", longestConsecutive([]int{}), 0)
	lc.Eq(t, "跨過零", longestConsecutive([]int{-1, 0, 1, 1}), 3)
}
