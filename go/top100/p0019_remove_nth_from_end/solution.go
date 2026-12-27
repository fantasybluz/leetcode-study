package p0019

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head} // 虛擬頭節點：要刪的是第一個節點時也不用特判
	fast, slow := dummy, dummy
	// fast 先走 n + 1 步，讓兩指標間隔 n 個節點
	for i := 0; i <= n; i++ {
		fast = fast.Next
	}
	for fast != nil {
		fast = fast.Next
		slow = slow.Next
	}
	// 此時 slow 停在「要刪節點」的前一個
	slow.Next = slow.Next.Next
	return dummy.Next
}
