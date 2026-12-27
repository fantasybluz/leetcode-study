package p0139

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", wordBreak("leetcode", []string{"leet", "code"}), true)
	lc.Eq(t, "可重複用", wordBreak("applepenapple", []string{"apple", "pen"}), true)
	lc.Eq(t, "拆不開", wordBreak("catsandog", []string{"cats", "dog", "sand", "and", "cat"}), false)
}
