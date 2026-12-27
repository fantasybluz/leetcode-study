package p0021

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	dummy := &ListNode{} // 虛擬頭節點，省去處理「第一個節點是誰」的特例
	tail := dummy
	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			tail.Next = list1
			list1 = list1.Next
		} else {
			tail.Next = list2
			list2 = list2.Next
		}
		tail = tail.Next
	}
	if list1 != nil { // 剩下的直接接上
		tail.Next = list1
	} else {
		tail.Next = list2
	}
	return dummy.Next
}
