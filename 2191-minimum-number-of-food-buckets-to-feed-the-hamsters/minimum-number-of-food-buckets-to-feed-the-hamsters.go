func minimumBuckets(hamsters string) int {
    if strings.Contains("H"+hamsters+"H", "HHH") {
        return -1
    }
    return strings.Count(hamsters, "H") - strings.Count(hamsters, "H.H")
}