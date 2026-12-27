package p0101

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "對稱", isSymmetric(lc.Tree(1, 2, 2, 3, 4, 4, 3)), true)
	lc.Eq(t, "結構不對稱", isSymmetric(lc.Tree(1, 2, 2, nil, 3, nil, 3)), false)
	lc.Eq(t, "只有根", isSymmetric(lc.Tree(1)), true)
}
