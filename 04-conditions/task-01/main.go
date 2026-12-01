package main

import "fmt"

func main() {

	var number int
	//fmt.Scan(&number)
	if number == 0 {
		fmt.Println("zero")
	} else if number > 0 {
		fmt.Println("positive")
	} else if number < 0 {
		fmt.Println("negative")
	}
}
