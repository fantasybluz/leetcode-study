package p0084

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", largestRectangleArea([]int{2, 1, 5, 6, 2, 3}), 10)
	lc.Eq(t, "兩根", largestRectangleArea([]int{2, 4}), 4)
	lc.Eq(t, "一樣高", largestRectangleArea([]int{3, 3, 3}), 9)
	lc.Eq(t, "中間凹", largestRectangleArea([]int{2, 1, 2}), 3)
}
