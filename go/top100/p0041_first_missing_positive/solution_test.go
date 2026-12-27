package p0041

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", firstMissingPositive([]int{1, 2, 0}), 3)
	lc.Eq(t, "範例二", firstMissingPositive([]int{3, 4, -1, 1}), 2)
	lc.Eq(t, "都太大", firstMissingPositive([]int{7, 8, 9}), 1)
	lc.Eq(t, "重複值", firstMissingPositive([]int{1, 1}), 2)
}
