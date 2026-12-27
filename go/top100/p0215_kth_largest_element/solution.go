package p0215

import (
	"container/heap"
	"sort"
)

func findKthLargest(nums []int, k int) int {
	// 小頂堆積只保留目前最大的 k 個數，堆頂就是其中最小的
	h := &intHeap{}
	for _, x := range nums {
		heap.Push(h, x)
		if h.Len() > k {
			heap.Pop(h) // 超過 k 個就丟掉最小的
		}
	}
	return h.IntSlice[0]
}

// 內嵌 sort.IntSlice 就有 Len、Less（由小到大）、Swap，只要補 Push 和 Pop
type intHeap struct{ sort.IntSlice }

func (h *intHeap) Push(x any) { h.IntSlice = append(h.IntSlice, x.(int)) }
func (h *intHeap) Pop() any {
	old := h.IntSlice
	x := old[len(old)-1]
	h.IntSlice = old[:len(old)-1]
	return x
}
