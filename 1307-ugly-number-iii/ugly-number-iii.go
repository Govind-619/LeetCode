func nthUglyNumber(n int, a int, b int, c int) int {
    ab, ac, bc := lcm(a, b), lcm(a, c), lcm(b, c)
    abc := lcm(ab, c)
    count := func(x int) int {  // ugly numbers up to x
        return x/a + x/b + x/c - x/ab - x/bc - x/ac + x/abc
    }

    high, low := bits.Mul64(uint64(n), uint64(abc))  // n * abc takes two 64-bit words
    jump, _ := bits.Div64(high, low, uint64(count(abc)))  // every abc numbers hold count(abc) ugly ones, evenly enough
    x := int(jump)
    x = max(x/a*a, x/b*b, x/c*c)  // the last ugly number up to x
    have := count(x)
    for have < n {  // too few: step to the next ugly number
        x = min(x-x%a+a, x-x%b+b, x-x%c+c)
        have++
    }
    for have > n {  // too many: step back to the previous one
        x--
        x = max(x/a*a, x/b*b, x/c*c)
        have--
    }
    return x
}

func gcd(x, y int) int {
    for y != 0 {
        x, y = y, x%y
    }
    return x
}

func lcm(x, y int) int {
    return x / gcd(x, y) * y
}