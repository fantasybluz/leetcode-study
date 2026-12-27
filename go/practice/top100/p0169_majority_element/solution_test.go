package p0169

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", majorityElement([]int{3, 2, 3}), 3)
	lc.Eq(t, "範例二", majorityElement([]int{2, 2, 1, 1, 1, 2, 2}), 2)
	lc.Eq(t, "單一元素", majorityElement([]int{5}), 5)
}
