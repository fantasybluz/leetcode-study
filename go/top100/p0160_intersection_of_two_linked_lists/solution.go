package p0160

func getIntersectionNode(headA, headB *ListNode) *ListNode {
	a, b := headA, headB
	// 走完自己的串列就換到對方的開頭，兩邊走的總長相同，必在交點或 nil 相遇
	for a != b {
		if a != nil {
			a = a.Next
		} else {
			a = headB
		}
		if b != nil {
			b = b.Next
		} else {
			b = headA
		}
	}
	return a
}
