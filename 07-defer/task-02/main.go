package main

import "fmt"

func main() {
	var connectionAvailable bool
	var sessionAvailable bool
	fmt.Scan(&connectionAvailable, &sessionAvailable)
	fmt.Println("start")
	runJob(connectionAvailable, sessionAvailable)
}

func runJob(connectionAvailable, sessionAvailable bool) {

	if connectionAvailable {
		fmt.Println("connection opened")
	} else {
		fmt.Println("connection error")
		return

	}
	defer fmt.Println("connection closed")

	if sessionAvailable {
		fmt.Println("session opened")
	} else {
		fmt.Println("session error")
		return
	}
	defer fmt.Println("session closed")
	if connectionAvailable && sessionAvailable {
		fmt.Println("processed")
	}
}
