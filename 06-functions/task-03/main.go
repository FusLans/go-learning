package main

import "fmt"

func main() {
	var initialBalance int
	var dailyDeposit int
	var goal int
	var maxDays int
	fmt.Scan(&initialBalance, &dailyDeposit, &goal, &maxDays)

	total, day, result := reachGoal(initialBalance, dailyDeposit, goal, maxDays)
	if result {
		fmt.Println(day, total)
	} else {
		fmt.Println("not found")
	}

}

func reachGoal(initialBalance, dailyDeposit, goal, maxDays int) (int, int, bool) {
	total := initialBalance
	day := 0
	for ; day < maxDays; day++ {
		if total >= goal {
			break
		}
		total += dailyDeposit
	}
	if total < goal {
		return 0, 0, false
	}
	return total, day, true

}
