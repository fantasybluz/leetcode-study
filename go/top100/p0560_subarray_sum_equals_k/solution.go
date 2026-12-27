package p0560

func subarraySum(nums []int, k int) int {
	cnt := map[int]int{0: 1} // 前綴和 -> 出現次數，先放空前綴
	sum, res := 0, 0
	for _, x := range nums {
		sum += x
		res += cnt[sum-k] // 不存在時得到 0，而且不會插入
		cnt[sum]++
	}
	return res
}
