package p0763

func partitionLabels(s string) []int {
	var last [26]int
	for i := range s {
		last[s[i]-'a'] = i
	}
	res := []int{}
	start, end := 0, 0
	for i := range s {
		end = max(end, last[s[i]-'a']) // 這段至少要延伸到這裡
		if i == end {                  // 可以切一刀
			res = append(res, end-start+1)
			start = i + 1
		}
	}
	return res
}
