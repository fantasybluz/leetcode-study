package p0025

func reverseKGroup(head *ListNode, k int) *ListNode {
	dummy := &ListNode{Next: head}
	groupPrev := dummy // 這一組前面的節點
	for {
		// 先確認後面還有沒有 k 個節點，不足 k 個就保持原樣
		kth := groupPrev
		for i := 0; i < k && kth != nil; i++ {
			kth = kth.Next
		}
		if kth == nil {
			break
		}
		groupNext := kth.Next
		// 反轉這一組：把 prev 初始成 groupNext，反轉完尾巴自動接上下一組
		prev, cur := groupNext, groupPrev.Next
		for cur != groupNext {
			nxt := cur.Next
			cur.Next = prev
			prev = cur
			cur = nxt
		}
		oldFirst := groupPrev.Next // 反轉後變成這一組的尾巴
		groupPrev.Next = kth       // kth 變成這一組的新頭
		groupPrev = oldFirst
	}
	return dummy.Next
}
