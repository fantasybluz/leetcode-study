package p0739

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", dailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73}), []int{1, 1, 4, 2, 1, 1, 0, 0})
	lc.Eq(t, "遞減", dailyTemperatures([]int{90, 80, 70}), []int{0, 0, 0})
	lc.Eq(t, "相等不算更暖", dailyTemperatures([]int{30, 30, 31}), []int{2, 1, 0})
}
