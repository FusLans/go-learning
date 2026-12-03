package main

import "fmt"

func main() {
	var start int
	var end int
	var target int
	fmt.Scan(&start, &end, &target)
	var sum int

	if start > end {
		fmt.Println("invalid")
	} else {
		for ; start <= end; start++ {
			sum += start
			if sum >= target {
				break
			}
		}
		if sum < target {
			fmt.Println("not found")
		} else {
			fmt.Println(start, sum)
		}
	}

}
