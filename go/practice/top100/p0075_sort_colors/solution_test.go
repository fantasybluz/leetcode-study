package p0075

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Mut([]int{2, 0, 2, 1, 1, 0}, sortColors), []int{0, 0, 1, 1, 2, 2})
	lc.Eq(t, "三個數", lc.Mut([]int{2, 0, 1}, sortColors), []int{0, 1, 2})
	lc.Eq(t, "只有 2", lc.Mut([]int{2, 2}, sortColors), []int{2, 2})
}
