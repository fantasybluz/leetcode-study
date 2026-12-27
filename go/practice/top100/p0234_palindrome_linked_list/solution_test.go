package p0234

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "偶數長度", isPalindrome(lc.List(1, 2, 2, 1)), true)
	lc.Eq(t, "奇數長度", isPalindrome(lc.List(1, 2, 3, 2, 1)), true)
	lc.Eq(t, "不是回文", isPalindrome(lc.List(1, 2)), false)
	lc.Eq(t, "單一節點", isPalindrome(lc.List(7)), true)
}
