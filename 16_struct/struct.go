package main

import (
	"fmt"
	"time"
)

//order struct
type order struct {
	id string
	amount int
	status string 
	createdAt time.Time  //nanoseconds precision
}

//func attached to the order struct
func (o *order) changeStatus(status string) {
	o.status = status
}

func newOrder(id string, amount int, status string) *order{
	myOrder := order {
		id: id,
		amount: amount,
		status: status,
	}

	return &myOrder
}

func main() {
	//if you dont set any value, then default value is zero value
	var o1 = order{
		id: "a1",
		amount: 300,
		status: "completed",
	}

	o2 := order{
		id: "a2",
	}

	o1.createdAt = time.Now()

	fmt.Println(o1)

	fmt.Println(o1.status)

	fmt.Println(o2)




	o1.changeStatus("done hai ji")
	fmt.Println(o1.status)



	//
	myOrder := newOrder("11", 123, "done")
	fmt.Println(*myOrder)


	//struct where we assign value here only coz we don't need multiple instances
	language := struct {
		id string
		name string
	} {
		"1",
		"go",
	} 
	fmt.Println(language)

}