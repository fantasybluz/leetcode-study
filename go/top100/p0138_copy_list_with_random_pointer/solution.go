package p0138

func copyRandomList(head *Node) *Node {
	if head == nil {
		return nil
	}
	// 1. 在每個原節點後面插入它的複製：A -> A' -> B -> B' ...
	for p := head; p != nil; p = p.Next.Next {
		p.Next = &Node{Val: p.Val, Next: p.Next}
	}
	// 2. 設定 Random：A' 的 Random 就是 A.Random 的下一個（也就是它的複製）
	for p := head; p != nil; p = p.Next.Next {
		if p.Random != nil {
			p.Next.Random = p.Random.Next
		}
	}
	// 3. 拆開兩條串列，並還原原串列
	newHead := head.Next
	for p := head; p != nil; p = p.Next {
		cp := p.Next // 不要取名 copy，會蓋掉內建函式
		p.Next = cp.Next
		if cp.Next != nil {
			cp.Next = cp.Next.Next
		}
	}
	return newHead
}
