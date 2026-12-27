package p0295

import (
	"container/heap"
	"sort"
)

type MedianFinder struct {
	lo *intHeap // 較小的一半；存負數，堆頂就是最大值
	hi *intHeap // 較大的一半，堆頂是最小值
}

func Constructor() MedianFinder {
	return MedianFinder{&intHeap{}, &intHeap{}}
}

func (f *MedianFinder) AddNum(num int) {
	// 先丟進左半，再把左半最大的移到右半，保證左半都 <= 右半
	heap.Push(f.lo, -num)
	heap.Push(f.hi, -heap.Pop(f.lo).(int))
	// 維持左半個數 >= 右半，且最多多 1 個
	if f.hi.Len() > f.lo.Len() {
		heap.Push(f.lo, -heap.Pop(f.hi).(int))
	}
}

func (f *MedianFinder) FindMedian() float64 {
	loTop, hiLen := -f.lo.IntSlice[0], f.hi.Len()
	if f.lo.Len() > hiLen {
		return float64(loTop)
	}
	return float64(loTop+f.hi.IntSlice[0]) / 2
}

type intHeap struct{ sort.IntSlice }

func (h *intHeap) Push(x any) { h.IntSlice = append(h.IntSlice, x.(int)) }
func (h *intHeap) Pop() any {
	old := h.IntSlice
	x := old[len(old)-1]
	h.IntSlice = old[:len(old)-1]
	return x
}
