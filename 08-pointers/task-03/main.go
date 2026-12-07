package main

import "fmt"

func main() {
	var primary int
	var backup int
	var quantity int
	fmt.Scan(&primary, &backup, &quantity)
	ok := reserveStock(&primary, &backup, quantity)
	if ok {
		fmt.Println(primary, backup)
	} else {
		fmt.Println("invalid")
	}
}

func reserveStock(primary, backup *int, quantity int) bool {
	if primary == nil || backup == nil || primary == backup {
		return false
	}
	if *primary < 0 || *backup < 0 || quantity <= 0 {
		return false
	}
	if *primary+*backup < quantity {
		return false
	}
	if *primary < quantity {
		*backup = *primary + *backup - quantity
		*primary = 0
	} else {
		*primary = *primary - quantity
	}
	return true
}
