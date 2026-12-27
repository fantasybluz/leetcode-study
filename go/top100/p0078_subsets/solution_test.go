package p0078

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqSet(t, "範例", subsets([]int{1, 2, 3}), [][]int{{}, {1}, {2}, {1, 2}, {3}, {1, 3}, {2, 3}, {1, 2, 3}})
	lc.EqSet(t, "一個數", subsets([]int{0}), [][]int{{}, {0}})
}
