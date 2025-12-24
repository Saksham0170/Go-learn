package main

import "fmt"

func changeNum(a int) {
	a = 5
	fmt.Println(a)
}

func changeNum2(a *int) {
	*a = 5
	fmt.Println(*a)
}

func main() {
	num := 2
	changeNum(num) //by value
	fmt.Println(num)


	changeNum2(&num) //by refrence
	fmt.Println(num)
}