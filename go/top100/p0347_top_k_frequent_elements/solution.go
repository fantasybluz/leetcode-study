package p0347

import "container/heap"

func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	for _, x := range nums {
		freq[x]++
	}
	// 小頂堆積依出現次數排序，只留 k 個出現最多的
	h := &freqHeap{}
	for val, cnt := range freq {
		heap.Push(h, pair{val, cnt})
		if h.Len() > k {
			heap.Pop(h)
		}
	}
	res := make([]int, 0, k)
	for _, p := range *h {
		res = append(res, p.val)
	}
	return res
}

type pair struct{ val, cnt int }
type freqHeap []pair

func (h freqHeap) Len() int           { return len(h) }
func (h freqHeap) Less(i, j int) bool { return h[i].cnt < h[j].cnt }
func (h freqHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *freqHeap) Push(x any)        { *h = append(*h, x.(pair)) }
func (h *freqHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
