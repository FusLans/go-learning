package main

import "fmt"

func main() {
	var start int
	var end int
	var skip int
	fmt.Scan(&start, &end, &skip)
	var count int
	var sum int
	if start > end {
		fmt.Println("invalid")
	} else {
		for ; start <= end; start++ {
			if start == skip {
				continue
			}
			sum += start
			count++
		}
		fmt.Println(count, sum)
	}
}
