package main

import "fmt"

func main() {
	var start int
	var end int
	var taget int
	fmt.Scan(&start, &end, &taget)
	var sum int

	if start > end {
		fmt.Println("invalid")
	} else {
		for ; start <= end; start++ {
			sum += start
			if sum >= taget {
				fmt.Println(start, sum)
				break
			}
		}
		if sum < taget {
			fmt.Println("not found")
		}
	}

}
