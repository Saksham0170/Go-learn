package main

import "fmt"

func main() {
	// var name string = "golang"
	//all the variables declared in go must be used, you can't just decalre a variable in go and not use it

	var naam string = "saksham"
	fmt.Println(naam)

	var clg = "msit"    //even if we don't specify the type it infers it if we assign the value
	fmt.Println(clg)

	var name2 int    //in case we are not assinging value direct here we need to specify type
	name2 = 2
	fmt.Println(name2)


	var isAdult bool = true
	fmt.Println(isAdult)


	//shorthand syntax to decalre and assign value 
	name3 := "golang"
	age2 := 2
	fmt.Println(name3, age2)

}