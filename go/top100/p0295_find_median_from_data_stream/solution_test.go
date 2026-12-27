package p0295

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	f := Constructor()
	got := []float64{}
	for _, x := range []int{1, 2, 3, -5, 10, 10} {
		f.AddNum(x)
		got = append(got, f.FindMedian())
	}
	lc.Eq(t, "逐一加入後的中位數", got, []float64{1, 1.5, 2, 1.5, 2, 2.5})
}
