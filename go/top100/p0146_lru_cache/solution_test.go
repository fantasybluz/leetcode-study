package p0146

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	c := Constructor(2)
	c.Put(1, 1)
	c.Put(2, 2)
	lc.Eq(t, "Get(1)", c.Get(1), 1)
	c.Put(3, 3)
	lc.Eq(t, "2 被淘汰", c.Get(2), -1)
	c.Put(4, 4)
	lc.Eq(t, "1 被淘汰", c.Get(1), -1)
	lc.Eq(t, "Get(3)", c.Get(3), 3)
	lc.Eq(t, "Get(4)", c.Get(4), 4)
	c.Put(3, 30)
	c.Put(5, 5)
	lc.Eq(t, "更新也算使用", []int{c.Get(3), c.Get(4), c.Get(5)}, []int{30, -1, 5})
}
