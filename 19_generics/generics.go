package main

import "fmt"

// func printSlice(items []int) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

// func printSlice[T any](items []T) {  //any and interface{} is same
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

func printSlice[T int | string](items []T) {  
	for _, item := range items {
		fmt.Println(item)
	}
}

func fun[T int | string, V string](a T, b V, c T){
	fmt.Println(a, b, c)
}

type stack[T int | string | bool] struct {
	elements []T 
}

func main() {
	arr := []int {1, 2, 3}
	names := []string {"go", "js"}
	printSlice(arr)
	printSlice(names)


	fun(2, "ss", 1)
	// fun("2", 2, 2) //will fail, T can be either string or int but all should be same, T is binded to the type
	// fun(1, 2, "2") //fail

	myStack := stack[string] {
		elements: []string{"golang", "js"},
	}

	fmt.Println(myStack)
}
