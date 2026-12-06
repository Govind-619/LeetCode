
func maxProduct(nums []int, k int, limit int) int {
    sum := 0
    for _, n := range nums {
        sum += n
    }
    if k > sum || k < -sum {
        return -1
    }

	dp := map[int]int{}
	return recur(nums, dp, k, limit, 0, 1, 0, -1)
}

func recur(nums []int, dp map[int]int, k, limit int, idx int, sign int8, sum, prod int) int {
	if idx == len(nums) {
		if sum == k && prod <= limit {
			return prod
		}
		return -1
	}

	key := getHash(idx, sign, sum, prod)

	if v, ok := dp[key]; ok {
		return v
	}

	dp[key] = -1
	// skip
	dp[key] = max(dp[key], recur(nums, dp, k, limit, idx+1, sign, sum, min(prod, limit + 1)))

	// take
	if prod == -1 {
		prod = nums[idx]
	} else {
		prod *= nums[idx]
	}
	dp[key] = max(dp[key], recur(nums, dp, k, limit, idx+1, -sign, sum+int(sign)*nums[idx], min(limit+1, prod)))
	return dp[key]
}


const MOD = 1e9 + 7
func getHash(idx int, sign int8, sum, prod int) int {
	hash := sum

    hash *= 150
	hash += idx

	hash *= 5000
	hash += (prod - 1)

	hash *= 2
    hash += max(int(sign), 0)

	return hash % MOD
}