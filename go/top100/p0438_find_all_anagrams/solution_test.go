package p0438

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", findAnagrams("cbaebabacd", "abc"), []int{0, 6})
	lc.Eq(t, "範例二", findAnagrams("abab", "ab"), []int{0, 1, 2})
	lc.Eq(t, "p 比 s 長", findAnagrams("a", "ab"), []int{})
}
