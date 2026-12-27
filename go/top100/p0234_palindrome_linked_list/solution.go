package p0234

func isPalindrome(head *ListNode) bool {
	// 1. 快慢指標找中點：fast 走兩步、slow 走一步
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	// 2. 反轉後半段
	var prev *ListNode
	for slow != nil {
		slow.Next, prev, slow = prev, slow, slow.Next
	}
	// 3. 前半與反轉後的後半逐一比較
	for p, q := head, prev; q != nil; p, q = p.Next, q.Next {
		if p.Val != q.Val {
			return false
		}
	}
	return true
}
