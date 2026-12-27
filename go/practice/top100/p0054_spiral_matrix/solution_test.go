package p0054

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", spiralOrder([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}), []int{1, 2, 3, 6, 9, 8, 7, 4, 5})
	lc.Eq(t, "範例二", spiralOrder([][]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}), []int{1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7})
	lc.Eq(t, "單列", spiralOrder([][]int{{1, 2, 3}}), []int{1, 2, 3})
	lc.Eq(t, "單行", spiralOrder([][]int{{1}, {2}, {3}}), []int{1, 2, 3})
}
