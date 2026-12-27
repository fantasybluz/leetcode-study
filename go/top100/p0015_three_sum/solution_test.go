package p0015

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqSet(t, "範例", threeSum([]int{-1, 0, 1, 2, -1, -4}), [][]int{{-1, -1, 2}, {-1, 0, 1}})
	lc.EqSet(t, "無解", threeSum([]int{0, 1, 1}), [][]int{})
	lc.EqSet(t, "全零", threeSum([]int{0, 0, 0, 0}), [][]int{{0, 0, 0}})
	lc.EqSet(t, "重複很多", threeSum([]int{-2, 0, 0, 2, 2}), [][]int{{-2, 0, 2}})
}
