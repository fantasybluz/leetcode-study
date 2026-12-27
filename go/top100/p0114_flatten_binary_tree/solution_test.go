package p0114

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", lc.Level(lc.Mut(lc.Tree(1, 2, 5, 3, 4, nil, 6), flatten)), lc.Level(lc.Tree(1, nil, 2, nil, 3, nil, 4, nil, 5, nil, 6)))
	lc.Eq(t, "空樹", lc.Mut(nil, flatten) == nil, true)
}
