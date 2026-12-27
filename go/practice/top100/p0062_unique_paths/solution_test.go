package p0062

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "3x7", uniquePaths(3, 7), 28)
	lc.Eq(t, "3x2", uniquePaths(3, 2), 3)
	lc.Eq(t, "1x1", uniquePaths(1, 1), 1)
}
