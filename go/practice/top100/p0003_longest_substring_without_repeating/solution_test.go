package p0003

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", lengthOfLongestSubstring("abcabcbb"), 3)
	lc.Eq(t, "全部相同", lengthOfLongestSubstring("bbbbb"), 1)
	lc.Eq(t, "範例三", lengthOfLongestSubstring("pwwkew"), 3)
	lc.Eq(t, "左界不能倒退", lengthOfLongestSubstring("abba"), 2)
	lc.Eq(t, "空字串", lengthOfLongestSubstring(""), 0)
}
