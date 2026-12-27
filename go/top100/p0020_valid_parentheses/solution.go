package p0020

func isValid(s string) bool {
	st := []byte{}
	for i := 0; i < len(s); i++ {
		// 遇到左括號，推入期待的右括號
		switch c := s[i]; c {
		case '(':
			st = append(st, ')')
		case '[':
			st = append(st, ']')
		case '{':
			st = append(st, '}')
		default:
			if len(st) == 0 || st[len(st)-1] != c {
				return false
			}
			st = st[:len(st)-1]
		}
	}
	return len(st) == 0 // 不能有沒關閉的左括號
}
