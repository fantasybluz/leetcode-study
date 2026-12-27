package p0032

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", longestValidParentheses("(()"), 2)
	lc.Eq(t, "範例二", longestValidParentheses(")()())"), 4)
	lc.Eq(t, "空字串", longestValidParentheses(""), 0)
	lc.Eq(t, "巢狀相接", longestValidParentheses("()(())"), 6)
}
