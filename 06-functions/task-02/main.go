package main

import "fmt"

func main() {
	var unitPrice int
	var quantity int
	var percent int
	fmt.Scan(&unitPrice, &quantity, &percent)
	total, status := orderTotal(unitPrice, quantity)
	if !status {
		fmt.Println("invalid")
	} else {
		priceWithDiscount, status := applyDiscount(total, percent)
		if !status {
			fmt.Println("invalid")
		} else {
			fmt.Println(priceWithDiscount)
		}
	}

}

func orderTotal(unitPrice, quantity int) (int, bool) {
	if unitPrice < 0 || quantity <= 0 {
		return 0, false
	}
	return unitPrice * quantity, true

}

func applyDiscount(total, percent int) (int, bool) {
	if total < 0 || percent < 0 || percent > 100 {
		return 0, false
	}
	discountAmount := total * percent / 100
	return total - discountAmount, true
}
