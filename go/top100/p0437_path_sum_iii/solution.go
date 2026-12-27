package p0437

func pathSum(root *TreeNode, targetSum int) int {
	cnt := map[int]int{0: 1} // 根到目前路徑上，各前綴和出現次數；先放 0 讓「從根開始」的路徑也算得到
	var dfs func(node *TreeNode, sum int) int
	dfs = func(node *TreeNode, sum int) int {
		if node == nil {
			return 0
		}
		sum += node.Val
		res := cnt[sum-targetSum]
		cnt[sum]++
		res += dfs(node.Left, sum)
		res += dfs(node.Right, sum)
		cnt[sum]-- // 回溯：離開這個節點，它的前綴和不屬於別條路徑
		return res
	}
	return dfs(root, 0)
}
