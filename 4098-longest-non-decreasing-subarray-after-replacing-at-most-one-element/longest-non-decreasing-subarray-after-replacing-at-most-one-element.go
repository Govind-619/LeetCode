func longestSubarray(nums []int) int {
    n := len(nums)
    left, right := make([]int, n), make([]int, n)  // the non-decreasing run that ends at i, that starts at i
    for i := range n {
        left[i], right[i] = 1, 1
    }
    for i := 1; i < n; i++ {
        if nums[i-1] <= nums[i] {
            left[i] = left[i-1] + 1
        }
    }
    for i := n - 2; i >= 0; i-- {
        if nums[i] <= nums[i+1] {
            right[i] = right[i+1] + 1
        }
    }

    ans := min(slices.Max(left)+1, n)  // a whole run and one replaced neighbour
    for i := 1; i < n-1; i++ {
        if nums[i-1] <= nums[i+1] {  // nums[i] replaced: two runs glued together
            ans = max(ans, left[i-1]+1+right[i+1])
        }
    }

    return ans
}