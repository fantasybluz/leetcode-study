package p0072

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", minDistance("horse", "ros"), 3)
	lc.Eq(t, "範例二", minDistance("intention", "execution"), 5)
	lc.Eq(t, "一邊空", minDistance("", "abc"), 3)
}
