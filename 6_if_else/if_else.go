package main

import "fmt"

func main() {
	age := 18

	if age == 18 {
		fmt.Println("18 it is")
	} else if age < 18 {
		fmt.Println("you can't vote bro")
	} else {
		fmt.Println("person is not an adult")
	}

	const hasPermission = true
	if age >= 18 && hasPermission {
		fmt.Println("you can proceed to vote")
	}
}