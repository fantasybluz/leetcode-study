package p0141

func hasCycle(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast { // 有環時快指標一定會追上慢指標
			return true
		}
	}
	return false
}
