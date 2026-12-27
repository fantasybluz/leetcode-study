package main

import (
	"bufio"
	"fmt"
	"os"
)

type myQueue struct {
	newest []int // 新元素一律放進「新」堆疊
	oldest []int // 頂端是最早進來的元素
}

func (q *myQueue) enqueue(x int) {
	q.newest = append(q.newest, x)
}

func (q *myQueue) peek() int {
	q.shift()
	return q.oldest[len(q.oldest)-1]
}

func (q *myQueue) dequeue() int {
	x := q.peek()
	q.oldest = q.oldest[:len(q.oldest)-1]
	return x
}

// 只有「舊」堆疊空了才整批倒過去 → 攤銷 O(1)
func (q *myQueue) shift() {
	if len(q.oldest) > 0 {
		return
	}
	for i := len(q.newest) - 1; i >= 0; i-- {
		q.oldest = append(q.oldest, q.newest[i])
	}
	q.newest = q.newest[:0]
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, op, x int
	fmt.Fscan(in, &n)
	q := &myQueue{}
	for ; n > 0; n-- {
		fmt.Fscan(in, &op)
		switch op {
		case 1:
			fmt.Fscan(in, &x)
			q.enqueue(x)
		case 2:
			q.dequeue()
		default:
			fmt.Fprintln(out, q.peek())
		}
	}
}
