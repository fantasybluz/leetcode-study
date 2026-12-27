package p0001

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int) // 數值 -> 索引
	for i, x := range nums {
		if j, ok := seen[target-x]; ok {
			return []int{j, i}
		}
		seen[x] = i // 先查再放，避免用到自己
	}
	return nil
}
