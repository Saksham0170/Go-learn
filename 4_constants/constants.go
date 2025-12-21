package main

import "fmt"

const age = 2

// naam := 3     //var shorthand does nto works outside function

var naam = "saksham" //this works

var abcd int = 2 //this works as well

func main() {
	const name = "go"
	//note that, there's no need to use constant we can just leave it declared no issues

	//also obv we can't change the value of const in go

	fmt.Println(name, naam, age, abcd)



	const (   //constant grouping
		port = 5000
		host = "localhost"
	)

	fmt.Println(port, host)
}