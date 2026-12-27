package p0139

func wordBreak(s string, wordDict []string) bool {
	dict := make(map[string]bool, len(wordDict))
	for _, w := range wordDict {
		dict[w] = true
	}
	n := len(s)
	dp := make([]bool, n+1)
	dp[0] = true // 空字串可以拆
	for i := 1; i <= n; i++ {
		for j := 0; j < i; j++ {
			if dp[j] && dict[s[j:i]] { // 最後一個單字是 s[j..i)
				dp[i] = true
				break
			}
		}
	}
	return dp[n]
}
