package p0208

type Trie struct {
	child [26]*Trie // 每個節點最多 26 個小寫字母分支
	isEnd bool      // 是否有單字在這裡結束
}

func Constructor() Trie {
	return Trie{}
}

func (t *Trie) Insert(word string) {
	cur := t
	for _, ch := range word {
		i := ch - 'a'
		if cur.child[i] == nil {
			cur.child[i] = &Trie{}
		}
		cur = cur.child[i]
	}
	cur.isEnd = true
}

func (t *Trie) Search(word string) bool {
	node := t.walk(word)
	return node != nil && node.isEnd // 必須是完整單字的結尾
}

func (t *Trie) StartsWith(prefix string) bool {
	return t.walk(prefix) != nil // 只要路徑存在就算
}

// 沿著字串往下走，走不下去回傳 nil
func (t *Trie) walk(s string) *Trie {
	cur := t
	for _, ch := range s {
		cur = cur.child[ch-'a']
		if cur == nil {
			return nil
		}
	}
	return cur
}
