package p0208

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	tr := Constructor()
	tr.Insert("apple")
	lc.Eq(t, "完整單字", tr.Search("apple"), true)
	lc.Eq(t, "只是前綴", tr.Search("app"), false)
	lc.Eq(t, "StartsWith", tr.StartsWith("app"), true)
	tr.Insert("app")
	lc.Eq(t, "插入後找得到", tr.Search("app"), true)
	lc.Eq(t, "不存在", tr.StartsWith("b"), false)
}
