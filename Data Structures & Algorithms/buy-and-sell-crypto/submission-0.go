func maxProfit(prices []int) int {
      l,r := 0,1

	  maxP := 0
	  for r < len(prices){
		if prices[l] < prices[r]{
			p := prices[r] - prices[l]
			if p > maxP {
				maxP = p
			}
		} else {
			l = r
		}
		r ++

	  }
	  return maxP
}
