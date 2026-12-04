package main

import "fmt"

func main() {
	var quantity int
	fmt.Scan(&quantity)
	processRequest(quantity)
}

func processRequest(quantity int) {
	fmt.Println("start")
	defer func() {
		fmt.Println("done")
	}()

	if quantity < 1 || quantity > 100 {
		fmt.Println("invalid")
		return
	} else {
		fmt.Println("accepted", quantity)
	}
}
