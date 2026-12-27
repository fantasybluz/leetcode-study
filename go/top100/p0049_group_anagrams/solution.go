package p0049

import "slices"

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)
	for _, s := range strs {
		cs := []byte(s)
		slices.Sort(cs) // 排序後的字串當分組鍵
		key := string(cs)
		groups[key] = append(groups[key], s)
	}
	res := make([][]string, 0, len(groups))
	for _, g := range groups {
		res = append(res, g)
	}
	return res
}
