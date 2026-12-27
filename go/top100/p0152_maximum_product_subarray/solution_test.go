package p0152

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", maxProduct([]int{2, 3, -2, 4}), 6)
	lc.Eq(t, "被零切斷", maxProduct([]int{-2, 0, -1}), 0)
	lc.Eq(t, "負負得正", maxProduct([]int{-2, 3, -4}), 24)
	lc.Eq(t, "單一負數", maxProduct([]int{-2}), -2)
}
