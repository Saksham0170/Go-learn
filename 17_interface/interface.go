package main

import "fmt"

type payment struct{
	gateway stripe
}

func (p payment) makePayment(amount float32) {
	// razorPayGateway := razorPay{}
	// razorPayGateway.pay(amount)
	// PaymentGateway := payment{}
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
	stripePG := stripe {}
	myPayment := payment {
		gateway: stripePG,
	}
	myPayment.makePayment(100)
}