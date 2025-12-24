package main

import "fmt"

type paymenter interface {
	pay(amount float32) //interface for the method
}
//we never wrote razorPay implements paymenter which we generally do in ts, go implecitly implements it if the signature of the interface and the struct is same

type payment struct {
	gateway paymenter
}

func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

type razorPay struct{}

func (r razorPay) pay(amount float32) {
	fmt.Println("making payment using razorpay-", amount)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe-", amount)
}

func main() {
	stripePG := stripe{}
	myPayment := payment{
		gateway: stripePG,
	}
	myPayment.makePayment(100)

	razorPG := razorPay{}
	myPayment2 := payment{
		gateway: razorPG,
	}
	myPayment2.makePayment(200.2)
}
