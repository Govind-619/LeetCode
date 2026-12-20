func subArrayRanges(nums []int) int64 {
    n := len(nums)
    maxima := func() (total int) {  // the sum of max over all subarrays
        stack := []int{-1}  // indices, their values go down
        for r := 0; r <= n; r++ {
            for len(stack) > 1 && (r == n || nums[stack[len(stack)-1]] <= nums[r]) {
                i := stack[len(stack)-1]
                stack = stack[:len(stack)-1]
                l := stack[len(stack)-1]
                total += nums[i] * (i - l) * (r - i)  // nums[i] is the max between l and r
            }
            stack = append(stack, r)
        }
        return
    }

    sum := maxima()
    for i := range nums {
        nums[i] = -nums[i]
    }
    return int64(sum + maxima())
}