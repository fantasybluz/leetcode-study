package p0763

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.Eq(t, "範例一", partitionLabels("ababcbacadefegdehijhklij"), []int{9, 7, 8})
	lc.Eq(t, "範例二", partitionLabels("eccbbbbdec"), []int{10})
	lc.Eq(t, "全不同", partitionLabels("abc"), []int{1, 1, 1})
}
