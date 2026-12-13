func replaceDigits(s string) string {
    a:=[]rune(s)

    for i,v := range a {
        if unicode.IsDigit(v){
            a[i] = a[i-1] + (v - '0') 
        }
    }

    return string(a)
    
}