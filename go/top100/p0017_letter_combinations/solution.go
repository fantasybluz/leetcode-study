package p0017

func letterCombinations(digits string) []string {
	res := []string{}
	if digits == "" {
		return res // 空輸入回傳空陣列
	}
	keys := []string{"", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}
	path := []byte{}
	var backtrack func(index int)
	backtrack = func(index int) {
		if index == len(digits) {
			res = append(res, string(path)) // 轉成 string 本身就會複製
			return
		}
		letters := keys[digits[index]-'0']
		for i := 0; i < len(letters); i++ {
			path = append(path, letters[i])
			backtrack(index + 1)
			path = path[:len(path)-1]
		}
	}
	backtrack(0)
	return res
}
