package main

import (
	"fmt"
	"time"
)

func main() {
	i := 2
	//simple switch
	switch i {
	case 1:
		fmt.Println(1)
	case 2:
		fmt.Println(2)
	default:     //not necessary to add
		fmt.Println("other")
	}


	//multiple condition switch

	switch time.Now().Weekday(){
	case time.Sunday, time.Saturday:
		fmt.Println("chutti hai ji")
	}

	//type switch 
	//in go we can pass a func inside a func, also we can store func as a variable
	whoAmI := func(i interface{}){
		switch i := i.(type) {
		case int:
			fmt.Println("int",i)
		case string:
			fmt.Println("string",i)
		default:
			fmt.Println("other")
		}
	}
	
	whoAmI("go")
}