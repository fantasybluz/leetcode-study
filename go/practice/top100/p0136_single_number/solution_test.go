package p0136

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", singleNumber([]int{4, 1, 2, 1, 2}), 4)
	lc.Eq(t, "負數", singleNumber([]int{-1, 3, 3}), -1)
	lc.Eq(t, "單一元素", singleNumber([]int{1}), 1)
}
