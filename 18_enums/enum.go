package main

import "fmt"

type OrderStatus int

const (
	Received OrderStatus = iota //iota is automatically increasing int kind of thing
	Confirmed
	Prepared
	Delivered
)

type Days string

const (
	Monday Days = "Monday"
	Tuesday Days = "Tuesday"
	Wednesday Days = "Wednesday"
)

func changeStatus(status OrderStatus) {
	fmt.Println("changing order status to", status)
}

func changeDay(day Days){
	fmt.Println(day)
}

func main() {
	changeStatus(Prepared)
	changeDay(Wednesday)
}