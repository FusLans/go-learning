package main

import "fmt"

func main() {
	var amount int
	var isMember bool
	fmt.Scan(&amount)
	fmt.Scan(&isMember)
	if amount >= 3000 || amount >= 1500 && isMember {
		fmt.Println("free")
	} else if amount < 0 {
		fmt.Println("invalid")
	} else {
		fmt.Println("paid")
	}

}
