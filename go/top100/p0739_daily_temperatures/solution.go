package p0739

func dailyTemperatures(temperatures []int) []int {
	ans := make([]int, len(temperatures))
	st := []int{} // 存索引，溫度由底到頂遞減
	for i, temp := range temperatures {
		for len(st) > 0 && temp > temperatures[st[len(st)-1]] {
			j := st[len(st)-1]
			st = st[:len(st)-1]
			ans[j] = i - j // 第 i 天就是 j 等待的更暖日子
		}
		st = append(st, i)
	}
	return ans
}
