package p1143

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例", longestCommonSubsequence("abcde", "ace"), 3)
	lc.Eq(t, "完全相同", longestCommonSubsequence("abc", "abc"), 3)
	lc.Eq(t, "沒有共同", longestCommonSubsequence("abc", "def"), 0)
}
