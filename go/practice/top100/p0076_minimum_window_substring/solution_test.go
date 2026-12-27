package p0076

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", minWindow("ADOBECODEBANC", "ABC"), "BANC")
	lc.Eq(t, "剛好相等", minWindow("a", "a"), "a")
	lc.Eq(t, "不夠用", minWindow("a", "aa"), "")
	lc.Eq(t, "大小寫不同", minWindow("aAb", "Ab"), "Ab")
}
