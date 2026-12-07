package main

import "fmt"

func main() {
	var stock int
	var quantity int
	fmt.Scan(&stock, &quantity)
	result := deductStock(&stock, quantity)
	if result {
		fmt.Println(stock)
	} else {
		fmt.Println("invalid")
	}

}

func deductStock(stock *int, quantity int) bool {
	if stock == nil {
		return false

	}

	if *stock < quantity || *stock < 0 || quantity < 0 {
		return false
	}

	*stock = *stock - quantity
	return true

}
