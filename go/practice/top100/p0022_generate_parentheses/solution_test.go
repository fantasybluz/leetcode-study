package p0022

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqAnyOrder(t, "n=3", generateParenthesis(3), []string{"((()))", "(()())", "(())()", "()(())", "()()()"})
	lc.EqAnyOrder(t, "n=1", generateParenthesis(1), []string{"()"})
	lc.Eq(t, "n=8 個數", len(generateParenthesis(8)), 1430)
}
