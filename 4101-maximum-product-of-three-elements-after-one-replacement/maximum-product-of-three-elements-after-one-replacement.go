func maxProduct(nums []int) int64 {
    a, b := 0, 0  // the largest and the second largest |x|
    for _, x := range nums {
        x = max(x, -x)
        if x > a {
            a, b = x, a
        } else if x > b {
            b = x
        }
    }
    return int64(a * b * 100_000)
}