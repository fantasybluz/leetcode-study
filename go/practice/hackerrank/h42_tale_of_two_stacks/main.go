// 42. Queues: A Tale of Two Stacks(用兩個堆疊做佇列)（中等）
// 題目：https://www.hackerrank.com/challenges/ctci-queue-using-two-stacks/problem
// 測試：go test ./practice/hackerrank/h42_tale_of_two_stacks

package main

import (
	"bufio"
	"fmt"
	"os"
)

type myQueue struct {
	// TODO: 需要哪些欄位？
}

func (q *myQueue) enqueue(x int) {
	panic("TODO: 在這裡寫你的解法")
}

func (q *myQueue) peek() int {
	panic("TODO: 在這裡寫你的解法")
}

func (q *myQueue) dequeue() int {
	panic("TODO: 在這裡寫你的解法")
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
