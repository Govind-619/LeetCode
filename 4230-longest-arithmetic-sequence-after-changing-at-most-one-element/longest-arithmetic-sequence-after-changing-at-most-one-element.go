func longestArithmetic(nums []int) int {
    n := len(nums)
    m := n + 1
    d := make([]float64, m)
    d[0], d[n] = math.NaN(), math.NaN()  // sentinels
    for j := 1; j < n; j++ {
        d[j] = float64(nums[j] - nums[j-1])
    }

    left, right := make([]int, m), make([]int, m)
    for j := range m {
        left[j], right[j] = 1, 1
    }
    for j := 1; j < m; j++ {
        if d[j] == d[j-1] {
            left[j] = left[j-1] + 1
        }
    }
    for j := m - 2; j >= 0; j-- {
        if d[j] == d[j+1] {
            right[j] = right[j+1] + 1
        }
    }

    ans := slices.Max(left) + 1  // a run and one free difference
    for j := 1; j < m-2; j++ {
        s := d[j] + d[j+1]  // j replaced: both difs become s / 2
        l, r := 0, 0
        if 2*d[j-1] == s {
            l = left[j-1]
        }
        if 2*d[j+2] == s {
            r = right[j+2]
        }
        ans = max(ans, l+2+r)
    }

    return min(ans, n-1) + 1
}