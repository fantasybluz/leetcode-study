package p0206

func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	cur := head
	for cur != nil {
		nxt := cur.Next // 先記住下一個，否則改完指標就找不到了
		cur.Next = prev
		prev = cur
		cur = nxt
	}
	return prev
}
