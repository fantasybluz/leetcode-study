package p0075

func sortColors(nums []int) {
	low, i, high := 0, 0, len(nums)-1
	for i <= high {
		switch nums[i] {
		case 0:
			nums[low], nums[i] = nums[i], nums[low]
			low++
			i++
		case 1:
			i++
		default:
			nums[i], nums[high] = nums[high], nums[i]
			high-- // 換過來的數還沒檢查，i 不動
		}
	}
}
