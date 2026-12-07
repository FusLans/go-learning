package main

import "fmt"

func main() {
	var source int
	var destination int
	var quantity int
	fmt.Scan(&source, &destination, &quantity)
	ok := transferStock(&source, &destination, quantity)
	if ok {
		fmt.Println(source, destination)
	} else {
		fmt.Println("invalid")
	}
}

func transferStock(source, destination *int, quantity int) bool {
	if source == nil || destination == nil {
		return false
	}
	if *source < 0 || *destination < 0 || quantity <= 0 {
		return false
	}
	if source == destination || *source < quantity {
		return false
	}

	*source = *source - quantity
	*destination = *destination + quantity
	return true

}
