package p0189

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", lc.Mut([]int{1, 2, 3, 4, 5, 6, 7}, func(a []int) { rotate(a, 3) }), []int{5, 6, 7, 1, 2, 3, 4})
	lc.Eq(t, "範例二", lc.Mut([]int{-1, -100, 3, 99}, func(a []int) { rotate(a, 2) }), []int{3, 99, -1, -100})
	lc.Eq(t, "k 大於 n", lc.Mut([]int{1, 2}, func(a []int) { rotate(a, 3) }), []int{2, 1})
}
