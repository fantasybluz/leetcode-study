package p0024

func swapPairs(head *ListNode) *ListNode {
	dummy := &ListNode{Next: head}
	prev := dummy // prev 指向「下一對」前面的節點
	for prev.Next != nil && prev.Next.Next != nil {
		a := prev.Next
		b := a.Next
		// prev -> a -> b -> rest  變成  prev -> b -> a -> rest
		a.Next = b.Next
		b.Next = a
		prev.Next = b
		prev = a // a 現在是這一對的尾巴
	}
	return dummy.Next
}
