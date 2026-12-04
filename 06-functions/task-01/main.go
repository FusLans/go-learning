package main

import "fmt"

func main() {
	var stock int
	var sold int
	fmt.Scan(&stock, &sold)
	remainder, status := remainingStock(stock, sold)
	if status {
		fmt.Println(remainder)
	} else {
		fmt.Println("invalid")
	}

}

func remainingStock(stock, sold int) (int, bool) {
	if stock < 0 || sold < 0 || stock-sold < 0 {
		return 0, false
	}
	return stock - sold, true
}
