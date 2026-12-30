func kthDistinct(arr []string, k int) string {
    a:= []string{}
    m:= make(map[string]int)
    for _,v:= range arr{
        m[v]++
    }
    for _,v:= range arr{
        if m[v] == 1{
            a= append(a,v)
        }
    }
    fmt.Println(a)
    if k-1<len(a){
    return a[k-1]
    }else{
        return ""
    }
}