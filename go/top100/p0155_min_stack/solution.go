package p0155

type MinStack struct {
	st []entry
}

type entry struct {
	val, curMin int // 值、到這層為止的最小值
}

func Constructor() MinStack {
	return MinStack{}
}

func (s *MinStack) Push(val int) {
	curMin := val
	if len(s.st) > 0 {
		curMin = min(curMin, s.GetMin())
	}
	s.st = append(s.st, entry{val, curMin}) // 同時記下這一層的最小值
}

func (s *MinStack) Pop() {
	s.st = s.st[:len(s.st)-1]
}

func (s *MinStack) Top() int {
	return s.st[len(s.st)-1].val
}

func (s *MinStack) GetMin() int {
	return s.st[len(s.st)-1].curMin
}
