package main

import "fmt"

func main() {
	var zone string
	var time int
	var price int
	fmt.Scan(&zone)
	fmt.Scan(&time)
	switch zone {
	case "center", "airport":
		price = 150 * time
		fmt.Println(price)
	case "residential":
		price = 90 * time
		fmt.Println(price)
	case "suburb":
		price = 60 * time
		fmt.Println(price)
	default:
		fmt.Println("invalid")
	}

}
