package p0279

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "n=12", numSquares(12), 3)
	lc.Eq(t, "n=13", numSquares(13), 2)
	lc.Eq(t, "n=7", numSquares(7), 4)
}
