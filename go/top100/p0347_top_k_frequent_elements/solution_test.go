package p0347

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqAnyOrder(t, "範例", topKFrequent([]int{1, 1, 1, 2, 2, 3}, 2), []int{1, 2})
	lc.EqAnyOrder(t, "單一元素", topKFrequent([]int{1}, 1), []int{1})
	lc.EqAnyOrder(t, "負數", topKFrequent([]int{4, -1, -1, 4, 4, 9}, 2), []int{4, -1})
}
