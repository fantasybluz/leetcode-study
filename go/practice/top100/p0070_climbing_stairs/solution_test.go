package p0070

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "n=1", climbStairs(1), 1)
	lc.Eq(t, "n=2", climbStairs(2), 2)
	lc.Eq(t, "n=3", climbStairs(3), 3)
	lc.Eq(t, "n=45", climbStairs(45), 1836311903)
}
