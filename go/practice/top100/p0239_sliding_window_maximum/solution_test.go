package p0239

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", maxSlidingWindow([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3), []int{3, 3, 5, 5, 6, 7})
	lc.Eq(t, "單一元素", maxSlidingWindow([]int{1}, 1), []int{1})
	lc.Eq(t, "遞減", maxSlidingWindow([]int{9, 8, 7, 6}, 2), []int{9, 8, 7})
}
