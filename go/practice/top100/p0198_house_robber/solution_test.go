package p0198

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", rob([]int{1, 2, 3, 1}), 4)
	lc.Eq(t, "範例二", rob([]int{2, 7, 9, 3, 1}), 12)
	lc.Eq(t, "隔兩間", rob([]int{2, 1, 1, 2}), 4)
}
