package main

import "fmt"

func main() {
	var zone string
	var hours int
	var price int
	fmt.Scan(&zone)
	fmt.Scan(&hours)
	if hours > 0 && hours < 25 {
		switch zone {
		case "center", "airport":
			price = 150 * hours
			if price < 600 {
				fmt.Println(price)
			} else {
				price = 600
				fmt.Println(price)
			}

		case "residential":
			price = 90 * hours
			if price < 600 {
				fmt.Println(price)
			} else {
				price = 600
				fmt.Println(price)
			}
		case "suburb":
			price = 60 * hours
			if price < 600 {
				fmt.Println(price)
			} else {
				price = 600
				fmt.Println(price)
			}
		default:
			fmt.Println("invalid")

		}
	} else {
		fmt.Println("invalid")

	}
}
