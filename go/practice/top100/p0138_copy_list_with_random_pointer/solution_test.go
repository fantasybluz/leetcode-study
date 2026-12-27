package p0138

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	a, b, c := &Node{Val: 7}, &Node{Val: 13}, &Node{Val: 11}
	a.Next, b.Next = b, c
	b.Random, c.Random = a, c
	got := copyRandomList(a)
	lc.Eq(t, "值", []int{got.Val, got.Next.Val, got.Next.Next.Val}, []int{7, 13, 11})
	lc.Eq(t, "長度", got.Next.Next.Next == nil, true)
	lc.Eq(t, "是新節點", got != a && got.Next != b && got.Next.Next != c, true)
	lc.Eq(t, "Random 指向複本", got.Random == nil && got.Next.Random == got && got.Next.Next.Random == got.Next.Next, true)
	lc.Eq(t, "原串列沒被改壞", a.Next == b && b.Next == c && c.Next == nil && b.Random == a, true)
	lc.Eq(t, "空串列", copyRandomList(nil) == nil, true)
}
