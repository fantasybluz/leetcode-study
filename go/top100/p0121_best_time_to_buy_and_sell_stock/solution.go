package p0121

func maxProfit(prices []int) int {
	minPrice, best := prices[0], 0
	for _, p := range prices {
		minPrice = min(minPrice, p)  // 到今天為止的最低買價
		best = max(best, p-minPrice) // 今天賣出的利潤
	}
	return best
}
