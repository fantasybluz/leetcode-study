package p0300

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lengthOfLIS([]int{10, 9, 2, 5, 3, 7, 101, 18}), 4)
	lc.Eq(t, "範例二", lengthOfLIS([]int{0, 1, 0, 3, 2, 3}), 4)
	lc.Eq(t, "全部相同", lengthOfLIS([]int{7, 7, 7}), 1)
}
