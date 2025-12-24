package main

import "fmt"

func sum(nums ...int) int{
	//this nums is a slice which we receive and we can loop of it
	total := 0
	for i := range nums{  
		total += nums[i]
	}
	return total
}

func printAll(elements ...interface{}) {
	for i := range elements {
		fmt.Println(elements[i])
	}
}

func main() {
	//a variadic function is a function which can accept variable number of arguments 0 or more of same type
	fmt.Println(1, 2, 3, 4, 5, "hello", true)  //variadic but also accept diff type arguments

	fmt.Println(sum(1, 4, 2, 3))

	printAll(1, 3, 10, 33, "go", "js", 67, true)
}