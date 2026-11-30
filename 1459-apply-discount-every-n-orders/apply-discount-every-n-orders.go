type Cashier struct {
    n, discount, customers int
    price                  map[int]int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
    price := map[int]int{}
    for i, id := range products {
        price[id] = prices[i]
    }
    return Cashier{n: n, discount: discount, price: price}
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
    this.customers++
    bill := 0
    for j, id := range product {
        bill += this.price[id] * amount[j]
    }
    if this.customers%this.n == 0 {
        return float64(bill*(100-this.discount)) / 100
    }
    return float64(bill)
}