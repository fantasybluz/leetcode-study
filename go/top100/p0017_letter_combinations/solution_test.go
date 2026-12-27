package p0017

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqAnyOrder(t, "範例", letterCombinations("23"), []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"})
	lc.EqAnyOrder(t, "空字串", letterCombinations(""), []string{})
	lc.Eq(t, "四個字母的鍵", len(letterCombinations("79")), 16)
}
