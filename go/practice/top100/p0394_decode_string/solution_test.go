package p0394

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", decodeString("3[a]2[bc]"), "aaabcbc")
	lc.Eq(t, "巢狀", decodeString("3[a2[c]]"), "accaccacc")
	lc.Eq(t, "後面有字", decodeString("2[abc]3[cd]ef"), "abcabccdcdcdef")
	lc.Eq(t, "多位數", decodeString("10[z]"), "zzzzzzzzzz")
}
