// 55. Tree: Huffman Decoding(Huffman 解碼)（中等）
// 題目：https://www.hackerrank.com/challenges/tree-huffman-decoding/problem
// 測試：go test ./practice/hackerrank/h55_huffman_decoding

package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strings"
)

type node struct {
	freq, order int
	data        byte // 內部節點用 0
	left, right *node
}

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳字串）
func decode(s string, root *node) string {
	panic("TODO: 在這裡寫你的解法")
}

type nodeHeap []*node

func (h nodeHeap) Len() int { return len(h) }

func (h nodeHeap) Less(i, j int) bool {
	if h[i].freq != h[j].freq {
		return h[i].freq < h[j].freq
	}
	return h[i].order < h[j].order // 同頻率時先建立的先出，讓結果固定
}

func (h nodeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *nodeHeap) Push(x any) { *h = append(*h, x.(*node)) }

func (h *nodeHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func buildHuffman(text string) *node {
	var cnt [256]int
	for i := 0; i < len(text); i++ {
		cnt[text[i]]++
	}
	h := &nodeHeap{}
	order := 0
	for c, f := range cnt {
		if f > 0 {
			heap.Push(h, &node{freq: f, order: order, data: byte(c)})
			order++
		}
	}
	if h.Len() == 1 { // 只有一種字元：補一個根，讓它的編碼是 "0"
		return &node{left: (*h)[0]}
	}
	for h.Len() > 1 {
		x, y := heap.Pop(h).(*node), heap.Pop(h).(*node)
		heap.Push(h, &node{freq: x.freq + y.freq, order: order, left: x, right: y})
		order++
	}
	return (*h)[0]
}

func collect(n *node, path string, code map[byte]string) {
	if n == nil {
		return
	}
	if n.left == nil && n.right == nil {
		code[n.data] = path
		return
	}
	collect(n.left, path+"0", code)
	collect(n.right, path+"1", code)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	text, _ := in.ReadString('\n') // 內容可能有空白，要整行讀
	text = strings.TrimRight(text, "\r\n ")
	root := buildHuffman(text)
	code := make(map[byte]string)
	collect(root, "", code)
	var enc strings.Builder
	for i := 0; i < len(text); i++ {
		enc.WriteString(code[text[i]])
	}
	fmt.Fprintln(out, decode(enc.String(), root))
}
