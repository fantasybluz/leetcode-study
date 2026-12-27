package p0155

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	s := Constructor()
	s.Push(-2)
	s.Push(0)
	s.Push(-3)
	lc.Eq(t, "最小值", s.GetMin(), -3)
	s.Pop()
	lc.Eq(t, "堆頂", s.Top(), 0)
	lc.Eq(t, "彈出後的最小值", s.GetMin(), -2)
}
