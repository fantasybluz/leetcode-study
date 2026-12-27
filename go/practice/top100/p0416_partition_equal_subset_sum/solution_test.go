package p0416

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "可以", canPartition([]int{1, 5, 11, 5}), true)
	lc.Eq(t, "總和是奇數", canPartition([]int{1, 2, 4}), false)
	lc.Eq(t, "總和偶數但不行", canPartition([]int{1, 2, 5}), false)
}
