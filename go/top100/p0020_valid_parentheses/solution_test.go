package p0020

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "多種括號", isValid("()[]{}"), true)
	lc.Eq(t, "巢狀", isValid("({[]})"), true)
	lc.Eq(t, "種類不對", isValid("(]"), false)
	lc.Eq(t, "交錯", isValid("([)]"), false)
	lc.Eq(t, "只有左括號", isValid("(("), false)
	lc.Eq(t, "只有右括號", isValid(")"), false)
}
