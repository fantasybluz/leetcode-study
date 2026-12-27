package p0169

func majorityElement(nums []int) int {
	candidate, count := 0, 0
	for _, x := range nums {
		if count == 0 {
			candidate = x // 換新的候選人
		}
		if x == candidate { // 同票加一，異票抵銷
			count++
		} else {
			count--
		}
	}
	return candidate
}
