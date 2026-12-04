package main

import "fmt"

func main() {
	var initialBalance int
	var dailyDeposit int
	var goal int
	var maxDays int
	fmt.Scan(&initialBalance, &dailyDeposit, &goal, &maxDays)

	day, total, reached := reachGoal(initialBalance, dailyDeposit, goal, maxDays)
	if reached {
		fmt.Println(day, total)
	} else {
		fmt.Println("not found")
	}

}

func reachGoal(initialBalance, dailyDeposit, goal, maxDays int) (int, int, bool) {
	balance := initialBalance
	day := 0
	for ; day < maxDays; day++ {
		if balance >= goal {
			break
		}
		balance += dailyDeposit
	}
	if balance < goal {
		return 0, 0, false
	}
	return day, balance, true

}
