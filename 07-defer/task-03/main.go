package main

import "fmt"

func main() {
	var planned int
	var failAt int
	fmt.Scan(&planned, &failAt)
	runBatch(planned, failAt)

}

func runBatch(planned, failAt int) {
	remaining := planned
	defer fmt.Println("initial", remaining)
	defer func() {
		fmt.Println("remaining", remaining)
	}()
	for item := 1; item <= planned; item++ {

		if failAt == item {
			fmt.Println("error", item)
			return
		}
		remaining--
	}
	fmt.Println("completed")
}
