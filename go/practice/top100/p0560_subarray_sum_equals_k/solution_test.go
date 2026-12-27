package p0560

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", subarraySum([]int{1, 1, 1}, 2), 2)
	lc.Eq(t, "範例二", subarraySum([]int{1, 2, 3}, 3), 2)
	lc.Eq(t, "正負抵消", subarraySum([]int{1, -1, 0}, 0), 3)
}
