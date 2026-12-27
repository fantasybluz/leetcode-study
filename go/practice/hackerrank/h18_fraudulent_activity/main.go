// 18. Fraudulent Activity Notifications(可疑交易通知)（中等）
// 題目：https://www.hackerrank.com/challenges/fraudulent-activity-notifications/problem
// 測試：go test ./practice/hackerrank/h18_fraudulent_activity

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func activityNotifications(expenditure []int, d int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, d int
	fmt.Fscan(in, &n, &d)
	fmt.Fprintln(out, activityNotifications(readInts(in, n), d))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
