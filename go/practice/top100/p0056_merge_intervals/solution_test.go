package p0056

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", merge([][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}), [][]int{{1, 6}, {8, 10}, {15, 18}})
	lc.Eq(t, "端點相接", merge([][]int{{1, 4}, {4, 5}}), [][]int{{1, 5}})
	lc.Eq(t, "包含、未排序", merge([][]int{{2, 3}, {1, 10}}), [][]int{{1, 10}})
}
