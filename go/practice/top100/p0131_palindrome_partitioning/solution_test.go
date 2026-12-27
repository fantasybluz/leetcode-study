package p0131

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqAnyOrder(t, "範例", partition("aab"), [][]string{{"a", "a", "b"}, {"aa", "b"}})
	lc.EqAnyOrder(t, "一個字母", partition("a"), [][]string{{"a"}})
	lc.Eq(t, "全部相同", len(partition("aaaaa")), 16)
}
