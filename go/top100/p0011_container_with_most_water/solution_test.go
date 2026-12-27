package p0011

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", maxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}), 49)
	lc.Eq(t, "兩根", maxArea([]int{1, 1}), 1)
	lc.Eq(t, "遞增", maxArea([]int{1, 2, 3, 4}), 4)
}
