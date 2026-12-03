package main

import "fmt"

func main() {
	var start int
	var end int
	var count int
	fmt.Scan(&start, &end)
	if start > end {
		fmt.Println("invalid")
	} else {
		for ; start <= end; start++ {
			count += start
		}
		fmt.Println(count)
	}

}
