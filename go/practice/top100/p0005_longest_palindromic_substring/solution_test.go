package p0005

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	got := longestPalindrome("babad")
	lc.Eq(t, "babad（bab 或 aba 都對）", got == "bab" || got == "aba", true)
	lc.Eq(t, "偶數長度", longestPalindrome("cbbd"), "bb")
	lc.Eq(t, "整串", longestPalindrome("racecar"), "racecar")
	lc.Eq(t, "一個字母", longestPalindrome("a"), "a")
}
